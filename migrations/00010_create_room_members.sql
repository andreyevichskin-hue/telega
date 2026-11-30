-- +goose Up
ALTER TABLE rooms ADD COLUMN kind TEXT NOT NULL DEFAULT 'group';

CREATE TABLE room_members (
    room TEXT NOT NULL REFERENCES rooms(name),
    user_id INTEGER NOT NULL REFERENCES users(id),
    joined_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (room, user_id)
);

CREATE INDEX idx_room_members_user ON room_members (user_id);

INSERT OR IGNORE INTO room_members (room, user_id)
SELECT room, user_id FROM rooms_reads WHERE room IN (SELECT name FROM rooms);

-- +goose Down
DROP INDEX idx_room_members_user;
DROP TABLE room_members;
ALTER TABLE rooms DROP COLUMN kind;
