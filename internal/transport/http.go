package transport

type infoResponse struct {
	Username string `json:"username"`
}

type handshakeRequest struct {
	ApplicationVersion string `json:"applicationVersion"`
}

type handshakeResponse struct {
	SessionToken string `json:"sessionToken,omitempty"`
	Message      string `json:"message,omitempty"`
}
