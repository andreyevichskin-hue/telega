package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gorilla/websocket"

	"telega/internal/auth"
	"telega/internal/chat"
	"telega/internal/storage"
)

type Config struct {
	CookieSecure bool
	Demo         bool
}

type Server struct {
	store    *storage.Store
	auth     *auth.Service
	rooms    *chat.Registry
	upgrader websocket.Upgrader
	cfg      Config
}

func NewServer(store *storage.Store, authService *auth.Service, rooms *chat.Registry, cfg Config) *Server {
	return &Server{store: store, auth: authService, rooms: rooms, cfg: cfg}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", s.requireAuth(s.wsHandler))
	mux.HandleFunc("GET /rooms", s.requireAuth(s.roomsHandler))
	mux.HandleFunc("POST /rooms", s.requireAuth(s.createRoomHandler))
	mux.HandleFunc("POST /rooms/{name}/members", s.requireAuth(s.addMemberHandler))
	mux.HandleFunc("POST /rooms/{name}/leave", s.requireAuth(s.leaveRoomHandler))
	mux.HandleFunc("POST /direct", s.requireAuth(s.directHandler))
	mux.HandleFunc("GET /users", s.requireAuth(s.usersHandler))
	mux.HandleFunc("GET /health", s.healthHandler)
	mux.HandleFunc("GET /config", s.configHandler)
	mux.HandleFunc("POST /register", s.registerHandler)
	mux.HandleFunc("POST /login", s.loginHandler)
	mux.HandleFunc("GET /me", s.requireAuth(s.meHandler))
	mux.HandleFunc("POST /logout", s.requireAuth(s.logoutHandler))
	mux.HandleFunc("POST /logout/all", s.requireAuth(s.logoutAllHandler))
	mux.HandleFunc("GET /{$}", serveFile("index.html"))
	mux.HandleFunc("GET /style.css", serveFile("style.css"))
	mux.HandleFunc("GET /script.js", serveFile("script.js"))
	return recoverMiddleware(mux)
}

func serveFile(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, path)
	}
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				log.Printf("panic in %s %s: %v\n%s", r.Method, r.URL.Path, v, debug.Stack())
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type userIDKey struct{}

func withUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

func userIDFrom(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey{}).(int64)
	return id, ok
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "Cookie not found", http.StatusUnauthorized)
			return
		}
		userID, err := s.auth.Authenticate(cookie.Value)
		if errors.Is(err, auth.ErrInvalidCredentials) {
			s.clearSessionCookie(w)
			http.Error(w, "Cookie not found", http.StatusUnauthorized)
			return
		}
		if err != nil {
			log.Printf("require auth: %v", err)
			http.Error(w, "unexpected error", http.StatusInternalServerError)
			return
		}
		r = r.WithContext(withUserID(r.Context(), userID))
		next(w, r)
	}
}

type user struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func decodeUser(r *http.Request) (user, error) {
	var u user
	err := json.NewDecoder(r.Body).Decode(&u)
	return u, err
}

func (s *Server) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		MaxAge:   30 * 24 * 60 * 60,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
	})
}

func (s *Server) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		MaxAge:   -1,
	})
}
