package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

var ErrUsernameTaken = errors.New("username taken")
var ErrRoomExists = errors.New("room already exists")

const (
	RoomGroup  = "group"
	RoomDirect = "direct"
)

const sessionIdle = "-7 days"
const sessionMaxAge = "-30 days"
const touchEvery = "-1 hour"

type Message struct {
	ID        int64     `json:"id"`
	Nickname  string    `json:"nickname"`
	Text      string    `json:"text"`
	ReplyTo   *int64    `json:"reply_to,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) SaveMessage(room, nickname, text string, replyTo *int64) (int64, time.Time, error) {
	var id int64
	var createdTime time.Time
	err := s.db.QueryRow("INSERT INTO messages (room, nickname, mes, reply_to_id) VALUES (?, ?, ?, ?) RETURNING id, created_at", room, nickname, text, replyTo).Scan(&id, &createdTime)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("save message room %q: %w", room, err)
	}
	return id, createdTime, nil
}

func (s *Store) MessagesSince(room string, afterID int64) ([]Message, error) {
	rows, err := s.db.Query("SELECT id, nickname, mes, reply_to_id, created_at FROM messages WHERE room = ? AND id > ? ORDER BY id ASC", room, afterID)
	if err != nil {
		return nil, fmt.Errorf("get messages since %d room %q: %w", afterID, room, err)
	}
	defer rows.Close()
	history, err := scanMessages(rows)
	if err != nil {
		return history, fmt.Errorf("get messages since %d room %q: %w", afterID, room, err)
	}
	return history, nil
}

func (s *Store) History(room string, limit int) ([]Message, error) {
	rows, err := s.db.Query("SELECT id, nickname, mes, reply_to_id, created_at FROM messages WHERE room = ? ORDER BY id DESC LIMIT ?", room, limit)
	if err != nil {
		return nil, fmt.Errorf("get history room %q: %w", room, err)
	}
	defer rows.Close()
	history, err := scanMessages(rows)
	slices.Reverse(history)
	if err != nil {
		return history, fmt.Errorf("get history room %q: %w", room, err)
	}
	return history, nil
}

func scanMessages(rows *sql.Rows) ([]Message, error) {
	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Nickname, &m.Text, &m.ReplyTo, &m.CreatedAt); err != nil {
			return msgs, fmt.Errorf("scan: %w", err)
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

func (s *Store) LastRead(userID int64, room string) (int64, bool, error) {
	var lastMsgID int64
	err := s.db.QueryRow("SELECT last_message_id FROM rooms_reads WHERE user_id = ? AND room = ?", userID, room).Scan(&lastMsgID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("get last read user %d room %q: %w", userID, room, err)
	}
	return lastMsgID, true, nil
}

func (s *Store) SaveLastRead(userID int64, room string, lastID int64) error {
	_, err := s.db.Exec(`INSERT INTO rooms_reads (user_id, room, last_message_id) VALUES (?, ?, ?)
		ON CONFLICT (user_id, room) DO UPDATE SET last_message_id = MAX(last_message_id, excluded.last_message_id)`,
		userID, room, lastID)
	if err != nil {
		return fmt.Errorf("save last read user %d room %q: %w", userID, room, err)
	}
	return nil
}

func (s *Store) UpdateMarkers(room string, markers map[int64]int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for userID, id := range markers {
		_, err = tx.Exec("UPDATE rooms_reads SET last_message_id = ? WHERE user_id = ? AND room = ? AND last_message_id < ?", id, userID, room, id)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

type Room struct {
	Name      string
	Kind      string
	CreatedAt time.Time
}

func (s *Store) Username(userID int64) (string, error) {
	var name string
	err := s.db.QueryRow("SELECT username FROM users WHERE id = ?", userID).Scan(&name)
	if err != nil {
		return "", fmt.Errorf("get username %d: %w", userID, err)
	}
	return name, nil
}

// UserByName returns sql.ErrNoRows (wrapped) when the user does not exist.
func (s *Store) UserByName(username string) (id int64, passwordHash []byte, err error) {
	err = s.db.QueryRow("SELECT id, password_hash FROM users WHERE username = ?", username).Scan(&id, &passwordHash)
	if err != nil {
		return 0, nil, fmt.Errorf("get user %q: %w", username, err)
	}
	return id, passwordHash, nil
}

// CreateUserWithSession inserts the user and their first session in one
// transaction, so a failed session never leaves a user without a way to log in.
func (s *Store) CreateUserWithSession(username string, passwordHash []byte, token string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("create user %q: %w", username, err)
	}
	defer tx.Rollback()
	result, err := tx.Exec("INSERT INTO users (username, password_hash) VALUES (?, ?)", username, passwordHash)
	if err != nil {
		return fmt.Errorf("create user %q: %w: %v", username, ErrUsernameTaken, err)
	}
	userID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("create user %q: %w", username, err)
	}
	if _, err = tx.Exec("INSERT INTO sessions (token, user_id, last_seen_at) VALUES (?, ?, CURRENT_TIMESTAMP)", token, userID); err != nil {
		return fmt.Errorf("create session user %d: %w", userID, err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("create user %q: %w", username, err)
	}
	return nil
}

func (s *Store) CreateSession(token string, userID int64) error {
	_, err := s.db.Exec("INSERT INTO sessions (token, user_id, last_seen_at) VALUES (?, ?, CURRENT_TIMESTAMP)", token, userID)
	if err != nil {
		return fmt.Errorf("create session user %d: %w", userID, err)
	}
	return nil
}

// UserIDBySession returns sql.ErrNoRows (wrapped) for an unknown token.
func (s *Store) UserIDBySession(token string) (int64, error) {
	var userID int64
	err := s.db.QueryRow("SELECT user_id FROM sessions WHERE token = ? AND last_seen_at > datetime('now', ?) AND created_at > datetime('now', ?)", token, sessionIdle, sessionMaxAge).Scan(&userID)
	if err != nil {
		return 0, fmt.Errorf("get session: %w", err)
	}
	return userID, nil
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec("DELETE FROM sessions WHERE token = ?", token)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Store) DeleteExpiredSessions() (int64, error) {
	result, err := s.db.Exec("DELETE FROM sessions WHERE last_seen_at <= datetime('now', ?) OR created_at <= datetime('now', ?)", sessionIdle, sessionMaxAge)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	rowsNum, _ := result.RowsAffected()
	return rowsNum, nil
}

func (s *Store) TouchSession(token string) error {
	_, err := s.db.Exec("UPDATE sessions SET last_seen_at = CURRENT_TIMESTAMP WHERE token = ? AND last_seen_at < datetime('now', ?)", token, touchEvery)
	if err != nil {
		return fmt.Errorf("update session: %w", err)
	}
	return nil
}

func (s *Store) DeleteUserSessions(userID int64) (int64, error) {
	result, err := s.db.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		return 0, fmt.Errorf("delete user sessions: %w", err)
	}
	rowsNum, _ := result.RowsAffected()
	return rowsNum, nil
}

func (s *Store) LastMessages() (map[string]Message, error) {
	result := make(map[string]Message)
	rows, err := s.db.Query("SELECT room, id, nickname, mes, created_at FROM messages WHERE id IN (SELECT MAX(id) FROM messages GROUP BY room)")
	if err != nil {
		return nil, fmt.Errorf("get room and message from db: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var room string
		var m Message
		err := rows.Scan(&room, &m.ID, &m.Nickname, &m.Text, &m.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("get room and message from rows: %w", err)
		}
		result[room] = m
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get room and message from rows: %w", err)
	}
	return result, nil
}

func (s *Store) UnreadCounts(userID int64, nickname string) (map[string]int, error) {
	rows, err := s.db.Query(`SELECT m.room, COUNT(*)
		FROM messages m
		JOIN room_members rm ON rm.room = m.room AND rm.user_id = ?
		LEFT JOIN rooms_reads r ON r.room = m.room AND r.user_id = ?
		WHERE m.id > COALESCE(r.last_message_id, 0) AND m.nickname != ?
		GROUP BY m.room`, userID, userID, nickname)
	if err != nil {
		return nil, fmt.Errorf("unread counts user %d: %w", userID, err)
	}
	defer rows.Close()
	counts := make(map[string]int)
	for rows.Next() {
		var room string
		var n int
		if err := rows.Scan(&room, &n); err != nil {
			return nil, fmt.Errorf("unread counts user %d: scan: %w", userID, err)
		}
		counts[room] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("unread counts user %d: %w", userID, err)
	}
	return counts, nil
}

func (s *Store) MemberRooms(userID int64) ([]Room, error) {
	rows, err := s.db.Query(`SELECT r.name, r.kind, r.created_at
		FROM rooms r
		JOIN room_members rm ON rm.room = r.name
		WHERE rm.user_id = ?`, userID)
	if err != nil {
		return nil, fmt.Errorf("member rooms user %d: %w", userID, err)
	}
	defer rows.Close()
	var rooms []Room
	for rows.Next() {
		var room Room
		if err := rows.Scan(&room.Name, &room.Kind, &room.CreatedAt); err != nil {
			return nil, fmt.Errorf("member rooms user %d: scan: %w", userID, err)
		}
		rooms = append(rooms, room)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("member rooms user %d: %w", userID, err)
	}
	return rooms, nil
}

func (s *Store) RoomParticipants(userID int64) (map[string][]string, error) {
	rows, err := s.db.Query(`SELECT rm.room, u.username
		FROM room_members rm
		JOIN users u ON u.id = rm.user_id
		WHERE rm.room IN (SELECT room FROM room_members WHERE user_id = ?)
		ORDER BY rm.joined_at`, userID)
	if err != nil {
		return nil, fmt.Errorf("room participants user %d: %w", userID, err)
	}
	defer rows.Close()
	result := make(map[string][]string)
	for rows.Next() {
		var room, username string
		if err := rows.Scan(&room, &username); err != nil {
			return nil, fmt.Errorf("room participants user %d: scan: %w", userID, err)
		}
		result[room] = append(result[room], username)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("room participants user %d: %w", userID, err)
	}
	return result, nil
}

func (s *Store) IsMember(room string, userID int64) (bool, error) {
	var member bool
	err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM room_members WHERE room = ? AND user_id = ?)", room, userID).Scan(&member)
	if err != nil {
		return false, fmt.Errorf("is member %q user %d: %w", room, userID, err)
	}
	return member, nil
}

func (s *Store) CreateGroup(name string, creatorID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("create group %q: %w", name, err)
	}
	defer tx.Rollback()
	result, err := tx.Exec("INSERT INTO rooms (name, kind) VALUES (?, ?) ON CONFLICT (name) DO NOTHING", name, RoomGroup)
	if err != nil {
		return fmt.Errorf("create group %q: %w", name, err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return fmt.Errorf("create group %q: %w", name, ErrRoomExists)
	}
	if _, err := tx.Exec("INSERT INTO room_members (room, user_id) VALUES (?, ?)", name, creatorID); err != nil {
		return fmt.Errorf("create group %q: add creator: %w", name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("create group %q: %w", name, err)
	}
	return nil
}

func (s *Store) AddMember(room string, userID int64) error {
	_, err := s.db.Exec("INSERT OR IGNORE INTO room_members (room, user_id) VALUES (?, ?)", room, userID)
	if err != nil {
		return fmt.Errorf("add member %q user %d: %w", room, userID, err)
	}
	return nil
}

func (s *Store) RemoveMember(room string, userID int64) error {
	_, err := s.db.Exec("DELETE FROM room_members WHERE room = ? AND user_id = ?", room, userID)
	if err != nil {
		return fmt.Errorf("remove member %q user %d: %w", room, userID, err)
	}
	return nil
}

func DirectRoomName(a, b int64) string {
	if a > b {
		a, b = b, a
	}
	return fmt.Sprintf("dm:%d:%d", a, b)
}

func (s *Store) OpenDirect(userID, peerID int64) (string, error) {
	name := DirectRoomName(userID, peerID)
	tx, err := s.db.Begin()
	if err != nil {
		return "", fmt.Errorf("open direct %q: %w", name, err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("INSERT INTO rooms (name, kind) VALUES (?, ?) ON CONFLICT (name) DO NOTHING", name, RoomDirect); err != nil {
		return "", fmt.Errorf("open direct %q: %w", name, err)
	}
	for _, id := range []int64{userID, peerID} {
		if _, err := tx.Exec("INSERT OR IGNORE INTO room_members (room, user_id) VALUES (?, ?)", name, id); err != nil {
			return "", fmt.Errorf("open direct %q: add member %d: %w", name, id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("open direct %q: %w", name, err)
	}
	return name, nil
}

func (s *Store) SearchUsers(prefix string, excludeID int64, limit int) ([]string, error) {
	escaped := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(prefix)
	rows, err := s.db.Query(`SELECT username FROM users
		WHERE username LIKE ? ESCAPE '\' AND id != ?
		ORDER BY username LIMIT ?`, escaped+"%", excludeID, limit)
	if err != nil {
		return nil, fmt.Errorf("search users %q: %w", prefix, err)
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("search users %q: scan: %w", prefix, err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("search users %q: %w", prefix, err)
	}
	return names, nil
}

func (s *Store) RoomKind(name string) (string, error) {
	var kind string
	err := s.db.QueryRow("SELECT kind FROM rooms WHERE name = ?", name).Scan(&kind)
	if err != nil {
		return "", fmt.Errorf("room kind %q: %w", name, err)
	}
	return kind, nil
}

func (s *Store) Ping(ctx context.Context) error {
	if err := s.db.PingContext(ctx); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}
	return nil
}
