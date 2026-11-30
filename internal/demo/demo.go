package demo

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"telega/internal/auth"
	"telega/internal/storage"
)

const (
	User     = "demo"
	Password = "demo"
)

type line struct {
	author  string
	text    string
	replyTo int
}

func Seed(store *storage.Store, authService *auth.Service) error {
	_, _, err := store.UserByName(User)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("demo seed: %w", err)
	}

	if _, err := authService.Register(User, Password); err != nil {
		return fmt.Errorf("demo seed: %w", err)
	}
	for _, name := range []string{"alice", "bob", "carol"} {
		password, err := randomPassword()
		if err != nil {
			return fmt.Errorf("demo seed: %w", err)
		}
		if _, err := authService.Register(name, password); err != nil {
			return fmt.Errorf("demo seed: %w", err)
		}
	}
	ids := make(map[string]int64)
	for _, name := range []string{User, "alice", "bob", "carol"} {
		id, _, err := store.UserByName(name)
		if err != nil {
			return fmt.Errorf("demo seed: %w", err)
		}
		ids[name] = id
	}

	team := "Команда telega"
	if err := group(store, ids, team, User, "alice", "bob", "carol"); err != nil {
		return err
	}
	lastID, err := post(store, team, []line{
		{author: "alice", text: "Всем привет! Это демо telega 👋"},
		{author: "bob", text: "Здесь работают группы, личные сообщения и ответы на сообщения"},
		{author: "carol", text: "Дважды кликни по сообщению, чтобы ответить на него"},
		{author: "bob", text: "Вот так выглядит ответ с цитатой", replyTo: 3},
		{author: "alice", text: "Клик по шапке чата открывает информацию о группе: участники, кто в сети, добавить человека"},
	})
	if err != nil {
		return err
	}
	if err := store.SaveLastRead(ids[User], team, lastID); err != nil {
		return fmt.Errorf("demo seed: %w", err)
	}

	goRoom := "Вопросы по Go"
	if err := group(store, ids, goRoom, "alice", "bob", User); err != nil {
		return err
	}
	if _, err := post(store, goRoom, []line{
		{author: "bob", text: "Зачем Hub закрывает канал done, а не отправляет в него значение?"},
		{author: "alice", text: "Закрытый канал читают все горутины сразу — так одним действием будятся все, кто ждёт <-done"},
		{author: "bob", text: "Понял, спасибо!"},
	}); err != nil {
		return err
	}

	direct, err := store.OpenDirect(ids[User], ids["alice"])
	if err != nil {
		return fmt.Errorf("demo seed: %w", err)
	}
	if _, err := post(store, direct, []line{
		{author: "alice", text: "Привет! Это личный чат"},
		{author: "alice", text: "Найди людей через поиск слева и напиши им — или создай свою группу в меню ☰"},
	}); err != nil {
		return err
	}
	return nil
}

func group(store *storage.Store, ids map[string]int64, name, creator string, members ...string) error {
	if err := store.CreateGroup(name, ids[creator]); err != nil {
		return fmt.Errorf("demo seed: %w", err)
	}
	for _, member := range members {
		if err := store.AddMember(name, ids[member]); err != nil {
			return fmt.Errorf("demo seed: %w", err)
		}
	}
	return nil
}

func post(store *storage.Store, room string, lines []line) (int64, error) {
	var saved []int64
	for _, l := range lines {
		var replyTo *int64
		if l.replyTo > 0 {
			replyTo = &saved[l.replyTo-1]
		}
		id, _, err := store.SaveMessage(room, l.author, l.text, replyTo)
		if err != nil {
			return 0, fmt.Errorf("demo seed: %w", err)
		}
		saved = append(saved, id)
	}
	return saved[len(saved)-1], nil
}

func randomPassword() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
