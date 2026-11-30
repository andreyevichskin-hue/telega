package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"telega/internal/auth"
	"telega/internal/storage"

	"github.com/gorilla/websocket"
)

const historyLimit = 50

type readMarker struct {
	Type       string `json:"type"`
	LastReadID int64  `json:"last_read_id"`
}

func (s *Server) wsHandler(w http.ResponseWriter, r *http.Request) { // 1 запуск на 1 клиента
	userID, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, "unexpected error", 500)
		return
	}
	nickname, err := s.store.Username(userID)
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	roomName := r.URL.Query().Get("room")
	member, err := s.store.IsMember(roomName, userID)
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	if !member {
		http.Error(w, "room not found", http.StatusNotFound)
		return
	}
	lastID, found, err := s.store.LastRead(userID, roomName)
	if err != nil {
		log.Printf("ws: %v", err)
		http.Error(w, "unexpected error", http.StatusInternalServerError)
		return
	}

	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("error %v", err)
		return
	}
	log.Println("client connected")
	hub := s.rooms.GetOrStartHub(roomName)
	if err := conn.WriteJSON(readMarker{Type: "read_marker", LastReadID: lastID}); err != nil {
		log.Printf("ws: send read marker: %v", err)
	}
	var history []storage.Message
	history, err = s.store.History(roomName, historyLimit)
	if err != nil {
		log.Printf("error %v", err)
	}
	if found && len(history) > 0 && lastID < history[0].ID {
		history, err = s.store.MessagesSince(roomName, lastID)
		if err != nil {
			log.Printf("error %v", err)
		}
	}
	for _, msg := range history {
		msg, err := json.Marshal(msg)
		if err != nil {
			log.Printf("error %v", err)
			continue
		}
		if err = conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("error %v", err)
		}
	}
	newLastID := lastID
	if len(history) > 0 {
		newLastID = history[len(history)-1].ID
	}
	if err := s.store.SaveLastRead(userID, roomName, newLastID); err != nil {
		log.Printf("ws: save bookmark: %v", err)
	}

	hub.Join(conn, nickname, userID)
}

type roomInfo struct {
	Kind         string           `json:"kind"`
	Peer         string           `json:"peer,omitempty"`
	Participants []string         `json:"participants"`
	Members      []string         `json:"members"`
	LastMessage  *storage.Message `json:"last_message"`
	CreatedAt    time.Time        `json:"created_at"`
	Unread       int              `json:"unread"`
}

func (s *Server) roomsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, "unexpected error", 500)
		return
	}
	rooms, err := s.store.MemberRooms(userID)
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	participants, err := s.store.RoomParticipants(userID)
	if err != nil {
		log.Printf("rooms: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	last, err := s.store.LastMessages()
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	nickname, err := s.store.Username(userID)
	if err != nil {
		log.Printf("rooms: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	unread, err := s.store.UnreadCounts(userID, nickname)
	if err != nil {
		log.Printf("rooms: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}

	result := make(map[string]roomInfo)
	for _, room := range rooms {
		var rI roomInfo
		m, ok := last[room.Name]
		if ok {
			rI.LastMessage = &m
		}
		rI.CreatedAt = room.CreatedAt
		rI.Unread = unread[room.Name]
		rI.Kind = room.Kind
		rI.Participants = participants[room.Name]
		if rI.Participants == nil {
			rI.Participants = []string{}
		}
		if room.Kind == storage.RoomDirect {
			for _, p := range rI.Participants {
				if p != nickname {
					rI.Peer = p
				}
			}
		}
		name := room.Name
		hub, ok := s.rooms.GetRoom(name)
		if !ok {
			rI.Members = []string{}
			result[name] = rI
			continue
		}
		rI.Members = hub.Members()
		result[name] = rI
	}

	response, err := json.Marshal(result)
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	w.Write(response)
}

type roomRequest struct {
	Name string `json:"name"`
}

const maxRoomName = 64

func (s *Server) createRoomHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, "unexpected error", 500)
		return
	}
	var req roomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "wrong JSON format", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || utf8.RuneCountInString(name) > maxRoomName || strings.HasPrefix(name, "dm:") {
		http.Error(w, "invalid room name", http.StatusBadRequest)
		return
	}
	err := s.store.CreateGroup(name, userID)
	if errors.Is(err, storage.ErrRoomExists) {
		http.Error(w, "room name is taken", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("create room: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"name": name})
}

type usernameRequest struct {
	Username string `json:"username"`
}

func (s *Server) memberRoom(w http.ResponseWriter, r *http.Request) (userID int64, room string, ok bool) {
	userID, ok = userIDFrom(r.Context())
	if !ok {
		http.Error(w, "unexpected error", 500)
		return 0, "", false
	}
	room = r.PathValue("name")
	member, err := s.store.IsMember(room, userID)
	if err != nil {
		log.Printf("member check: %v", err)
		http.Error(w, "unexpected error", 500)
		return 0, "", false
	}
	if !member {
		http.Error(w, "room not found", http.StatusNotFound)
		return 0, "", false
	}
	return userID, room, true
}

func (s *Server) addMemberHandler(w http.ResponseWriter, r *http.Request) {
	_, room, ok := s.memberRoom(w, r)
	if !ok {
		return
	}
	kind, err := s.store.RoomKind(room)
	if err != nil {
		log.Printf("add member: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	if kind != storage.RoomGroup {
		http.Error(w, "can't add members to a direct chat", http.StatusBadRequest)
		return
	}
	var req usernameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "wrong JSON format", http.StatusBadRequest)
		return
	}
	newID, _, err := s.store.UserByName(req.Username)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("add member: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	if err := s.store.AddMember(room, newID); err != nil {
		log.Printf("add member: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) leaveRoomHandler(w http.ResponseWriter, r *http.Request) {
	userID, room, ok := s.memberRoom(w, r)
	if !ok {
		return
	}
	kind, err := s.store.RoomKind(room)
	if err != nil {
		log.Printf("leave room: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	if kind != storage.RoomGroup {
		http.Error(w, "can't leave a direct chat", http.StatusBadRequest)
		return
	}
	if err := s.store.RemoveMember(room, userID); err != nil {
		log.Printf("leave room: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) directHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, "unexpected error", 500)
		return
	}
	var req usernameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "wrong JSON format", http.StatusBadRequest)
		return
	}
	peerID, _, err := s.store.UserByName(req.Username)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("direct: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	if peerID == userID {
		http.Error(w, "can't start a chat with yourself", http.StatusBadRequest)
		return
	}
	room, err := s.store.OpenDirect(userID, peerID)
	if err != nil {
		log.Printf("direct: %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": room})
}

const userSearchLimit = 20

func (s *Server) usersHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, "unexpected error", 500)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	names := []string{}
	if q != "" {
		found, err := s.store.SearchUsers(q, userID, userSearchLimit)
		if err != nil {
			log.Printf("users: %v", err)
			http.Error(w, "unexpected error", 500)
			return
		}
		if found != nil {
			names = found
		}
	}
	writeJSON(w, http.StatusOK, names)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

func (s *Server) registerHandler(w http.ResponseWriter, r *http.Request) {
	u, err := decodeUser(r)
	if err != nil {
		http.Error(w, "wrong JSON format", http.StatusBadRequest)
		log.Printf("error %v", err)
		return
	}
	token, err := s.auth.Register(u.Username, u.Password)
	if errors.Is(err, storage.ErrUsernameTaken) {
		http.Error(w, "try another username", http.StatusInternalServerError)
		log.Printf("error %v", err)
		return
	}
	if err != nil {
		http.Error(w, "unexpected error", 500)
		log.Printf("error %v", err)
		return
	}
	s.setSessionCookie(w, token)

	w.Write([]byte("successful registration"))
}

func (s *Server) loginHandler(w http.ResponseWriter, r *http.Request) {
	u, err := decodeUser(r)
	if err != nil {
		http.Error(w, "wrong JSON format", http.StatusBadRequest)
		log.Printf("error %v", err)
		return
	}
	token, err := s.auth.Login(u.Username, u.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		http.Error(w, "Incorrect login or password", 401)
		return
	}
	if err != nil {
		http.Error(w, "unexpected error", 500)
		log.Printf("error %v", err)
		return
	}
	s.setSessionCookie(w, token)

	w.Write([]byte("logged in"))
}

func (s *Server) meHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, "unexpected error", 500)
		return
	}
	nickname, err := s.store.Username(userID)
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"username": nickname})
}

func (s *Server) logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session")
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	token := cookie.Value
	err = s.auth.Logout(token)
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusOK)
}

func (s *Server) logoutAllHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFrom(r.Context())
	if !ok {
		http.Error(w, "unexpected error", 500)
		return
	}
	err := s.auth.LogoutAll(userID)
	if err != nil {
		log.Printf("error %v", err)
		http.Error(w, "unexpected error", 500)
		return
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusOK)
}

const healthTimeout = 2 * time.Second

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), healthTimeout)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		log.Printf("health: %v", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) configHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"demo": s.cfg.Demo})
}
