package transport

import "github.com/augustofrade/orson/internal/store"

type response struct {
	Message string `json:"message,omitempty"`
}

type infoResponse struct {
	Username string `json:"username"`
}

type handshakeRequest struct {
	ApplicationVersion string `json:"applicationVersion"`
}

type handshakeResponse struct {
	response
	SessionToken string `json:"sessionToken,omitempty"`
}

type contentRespose struct {
	Text  string                 `json:"text,omitempty"`
	Files map[string]*store.File `json:"files"`
}
