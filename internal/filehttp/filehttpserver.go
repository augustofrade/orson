package filehttp

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os/user"
	"sync"

	"github.com/augustofrade/orson/internal"
)

type ActiveSession struct {
	Token string
}

type FileServer struct {
	port int
	// Server responds only one client.
	Session *ActiveSession
	mu      *sync.RWMutex
}

// TODO: Add ServedContent struct parameter with type of content (file, directory, text), name (with omitempty because of 'text' type) etc.
func NewServer(port int) *FileServer {
	return &FileServer{
		port: port,
		mu:   &sync.RWMutex{},
	}
}

func NewSession() *ActiveSession {
	return &ActiveSession{
		Token: GenerateToken(),
	}
}

func (s *FileServer) Start() {
	addr := "localhost:" + fmt.Sprint(s.port)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /info", s.infoHandler)

	mux.HandleFunc("POST /handshake", s.handshakeHandler)

	http.ListenAndServe(addr, mux)
}

func (s *FileServer) handshakeHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if len(body) == 0 || err != nil {
		badRequest(&w, handshakeResponse{
			Message: "Expected valid handshake request body",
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
	s.Session = NewSession()
	s.mu.Unlock()

	ok(&w, handshakeResponse{
		SessionToken: s.Session.Token,
	})
}

func (s *FileServer) infoHandler(w http.ResponseWriter, r *http.Request) {
	username := ""
	if user, err := user.Current(); err == nil {
		username = user.Name
	}

	ok(&w, infoResponse{
		Username: username,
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

func ok(w *http.ResponseWriter, resp any) {
	JSON(w, resp, http.StatusOK)
}

func JSON(w *http.ResponseWriter, resp any, status int) {
	(*w).WriteHeader(status)
	(*w).Header().Set("Content-Type", "application/json")
	json.NewEncoder(*w).Encode(resp)
}
