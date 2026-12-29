package transport

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/user"
	"strconv"
	"sync"

	"github.com/augustofrade/orson/internal"
	"github.com/augustofrade/orson/internal/store"
)

type ActiveSession struct {
	Token string
}

type Server struct {
	port int
	// Server responds only one client.
	session *ActiveSession
	mu      *sync.RWMutex
	store   *store.Store
}

func NewServer(port int) *Server {
	return &Server{
		port:  port,
		mu:    &sync.RWMutex{},
		store: store.NewStore(),
	}
}

func NewSession() *ActiveSession {
	return &ActiveSession{
		Token: GenerateToken(),
	}
}

func (s *Server) Start() {
	addr := "localhost:" + fmt.Sprint(s.port)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /info", s.infoHandler)

	mux.HandleFunc("POST /handshake", s.handshakeHandler)

	mux.Handle("GET /content", s.requireToken(http.HandlerFunc(s.contentHandler)))

	mux.Handle("GET /transfer/{fileId}", s.requireToken(http.HandlerFunc(s.transferHandler)))

	mux.Handle("POST /complete", s.requireToken(http.HandlerFunc(s.completeTransferHandler)))

	http.ListenAndServe(addr, mux)
}

func (s *Server) handshakeHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if len(body) == 0 || err != nil {
		badRequest(&w, handshakeResponse{
			Message: "Expected handshake request body",
		})
		return
	}

	var req handshakeRequest
	if err = json.Unmarshal(body, &req); err != nil {
		badRequest(&w, handshakeResponse{
			Message: "Error parsing request body",
		})
		return
	}

	if req.ApplicationVersion == "" {
		badRequest(&w, handshakeResponse{
			Message: "applicationVersion is required",
		})
		return
	}

	// TODO: move business logic elsewhere

	v := internal.CurrentBuildVersion
	if req.ApplicationVersion != v {
		upgradeRequired(&w, handshakeResponse{
			Message: "Orson client and server are in different versions. Expected: " + v,
		})
		return
	}

	s.mu.Lock()
	s.session = NewSession()
	s.mu.Unlock()

	ok(&w, handshakeResponse{
		SessionToken: s.session.Token,
	})
}

func (s *Server) infoHandler(w http.ResponseWriter, r *http.Request) {
	username := ""
	if user, err := user.Current(); err == nil {
		username = user.Name
	}

	ok(&w, infoResponse{
		Username: username,
	})
}

func (s *Server) contentHandler(w http.ResponseWriter, r *http.Request) {
	resp := contentRespose{
		Text:  s.store.Text,
		Files: s.store.Files(),
	}

	ok(&w, resp)
}

func (s *Server) transferHandler(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("fileId")
	f, ok := s.store.File(id)
	if !ok {
		notFound(&w, response{
			Message: "File not found in transfer list",
		})
		return
	}

	file, err := os.Open(f.FullPath())
	if err != nil {
		badRequest(&w, response{
			Message: "Failed opening file to transfer",
		})
		return
	}

	stat, err := file.Stat()
	if err != nil {
		badRequest(&w, response{
			Message: "Failed retrieving file information to transfer",
		})
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename="+f.Name())
	w.Header().Set("Content-Type", r.Header.Get("Content-Type"))
	w.Header().Set("Content-Length", strconv.FormatInt(stat.Size(), 10))

	http.ServeContent(w, r, f.Name(), stat.ModTime(), file)

}

func (s *Server) completeTransferHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.session = nil
	s.mu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) requireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.session == nil {
			unauthorized(&w, response{
				Message: "Handshake not established",
			})
			return
		}

		if r.Header.Get("Authorization") != "Bearer "+s.session.Token {
			unauthorized(&w, response{
				Message: "Invalid session",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Random 256 bits token string
func GenerateToken() string {
	b := make([]byte, 32)
	// never returns error
	rand.Read(b)

	return hex.EncodeToString(b)
}

// Helpers for http response

func upgradeRequired(w *http.ResponseWriter, resp any) {
	JSON(w, resp, http.StatusUpgradeRequired)
}

func badRequest(w *http.ResponseWriter, resp any) {
	JSON(w, resp, http.StatusBadRequest)
}

func notFound(w *http.ResponseWriter, resp any) {
	JSON(w, resp, http.StatusNotFound)
}

func ok(w *http.ResponseWriter, resp any) {
	JSON(w, resp, http.StatusOK)
}

func unauthorized(w *http.ResponseWriter, resp any) {
	JSON(w, resp, http.StatusUnauthorized)
}

func JSON(w *http.ResponseWriter, resp any, status int) {
	(*w).WriteHeader(status)
	(*w).Header().Set("Content-Type", "application/json")
	json.NewEncoder(*w).Encode(resp)
}
