package transport

import (
	"bytes"
	"encoding/json/v2"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/augustofrade/orson/internal"
	"github.com/augustofrade/orson/internal/store"
)

func TestInfo(t *testing.T) {
	server, req, rec := createTestServer("GET", "/info", nil)

	server.infoHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status %d, want %d", rec.Code, http.StatusOK)
	}

	var resp infoResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)

	if resp.Username == "" {
		t.Error("resp.Username is empty")
	}
}

func TestHandshake(t *testing.T) {

	ver := internal.CurrentBuildVersion

	tests := []struct {
		name         string
		body         *handshakeRequest
		want         int
		validateResp bool
	}{
		{"without body", nil, http.StatusBadRequest, false},
		{"with empty body", &handshakeRequest{}, http.StatusBadRequest, false},
		{"with invalid body", &handshakeRequest{ApplicationVersion: "test"}, http.StatusUpgradeRequired, false},
		{"with valid body", &handshakeRequest{ApplicationVersion: ver}, http.StatusOK, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, _ := json.Marshal(tt.body)

			server, req, rec := createTestServer("POST", "/handshake", bytes.NewReader(b))

			server.handshakeHandler(rec, req)

			if rec.Code != tt.want {
				t.Errorf("Status %d, want %d", rec.Code, tt.want)
			}

			if !tt.validateResp {
				return
			}

			var resp handshakeResponse
			err := json.Unmarshal(rec.Body.Bytes(), &resp)
			if err != nil {
				t.Error(err)
				return
			}
			if resp.SessionToken == "" {
				t.Error("empty SessionToken, expected valid string")
			}

			t.Logf("SessionToken = %s", resp.SessionToken)

		})
	}
}

func TestContent(t *testing.T) {
	file1 := &store.File{
		Size:         123,
		RelativePath: "file_1.txt",
	}
	file2 := &store.File{
		Size:         123,
		RelativePath: "file_2.txt",
	}

	tests := []struct {
		name  string
		text  string
		files []*store.File
	}{
		{"with text", "Sample text", nil},
		{"with one file", "", []*store.File{file1}},
		{"with two files", "", []*store.File{file1, file2}},
		{"with two files and text", "Sample text", []*store.File{file1, file2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, req, rec := createTestServer("GET", "/content", nil)
			server.store.AddFiles(tt.files)
			if tt.text != "" {
				server.store.Text = tt.text
			}

			server.contentHandler(rec, req)

			var resp contentRespose
			err := json.Unmarshal(rec.Body.Bytes(), &resp)
			if err != nil {
				t.Error(err)
				return
			}

			if tt.text != resp.Text {
				t.Errorf("text: got '%s', want '%s'", resp.Text, tt.text)
				return
			}

			for k := range resp.Files {
				if len(k) < 16 {
					t.Errorf("Expected hex string of 16 char length, got %d", len(k))
					return
				}

				if len(tt.files) != len(resp.Files) {
					t.Errorf("got %d files, want %d", len(resp.Files), len(tt.files))
					return
				}
			}
		})
	}
}

func TestTransfer(t *testing.T) {

	tempDir := filepath.Join(os.TempDir(), "files_test")
	os.MkdirAll(filepath.Join(tempDir, "subdir"), 0755)
	defer os.RemoveAll(tempDir)

	file1, err := createSampleFile(tempDir, "file_1.txt", "Sample file 1")
	if err != nil {
		t.Error(err)
		return
	}
	file2, err := createSampleFile(tempDir, "subdir/file_2.txt", "Sample file 2")
	if err != nil {
		t.Error(err)
		return
	}

	tests := []struct {
		name      string
		files     []*store.File
		useId     bool
		want      int
		checkBody bool
	}{
		{"no id passed", []*store.File{file1}, false, 404, false},
		{"file in root", []*store.File{file1}, true, 200, true},
		{"file in subdir", []*store.File{file2}, true, 200, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := NewServer(3000)
			server.store.AddFiles(tt.files)
			req := httptest.NewRequest("GET", "/transfer", nil)
			rec := httptest.NewRecorder()

			if tt.useId {
				fileId := slices.Collect(maps.Keys(server.store.Files()))[0]
				req.SetPathValue("fileId", fileId)
			}

			server.transferHandler(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d",
					rec.Code, tt.want)
				return
			}

			if !tt.checkBody {
				return
			}

			body, err := io.ReadAll(rec.Body)
			if err != nil {
				t.Error(err)
				return
			}

			if len(body) == 0 {
				t.Error("empty body, expected valid content")
			}
			t.Logf("Received content: '%s'", string(body))
		})
	}
}

func TestSessionComplete(t *testing.T) {
	server, req, rec := createTestServer("POST", "/complete", nil)

	server.session = NewSession()

	server.completeTransferHandler(rec, req)

	if rec.Code != http.StatusNoContent || server.session != nil {
		t.Error("Expected session to be cleared")
	}
}

func TestAuthMiddleware(t *testing.T) {
	server := NewServer(3000)
	server.session = NewSession()

	token := server.session.Token

	tests := []struct {
		name   string
		header string
		want   int
		called bool
	}{
		{"no header", "", 401, false},
		{"wrong token", "Bearer orson", 401, false},
		{"wrong scheme", "Basic nothing", 401, false},
		{"valid token", "Bearer " + token, 200, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
			})

			req := httptest.NewRequest("GET", "/content", nil)
			rec := httptest.NewRecorder()
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			server.requireToken(next).ServeHTTP(rec, req)

			if rec.Code != tt.want || tt.called != called {
				t.Errorf("status = %d, called = %t; want %d, %t",
					rec.Code, called, tt.want, tt.called)
			}
		})
	}
}

func createTestServer(method, route string, body io.Reader) (*Server, *http.Request, *httptest.ResponseRecorder) {
	server := NewServer(3000)
	req := httptest.NewRequest(method, route, body)
	rec := httptest.NewRecorder()

	return server, req, rec
}

func createSampleFile(basePath, relativePath, content string) (*store.File, error) {
	err := os.WriteFile(filepath.Join(basePath, relativePath), []byte(content), 0644)
	if err != nil {
		return nil, err
	}
	stat, err := os.Stat(basePath)
	if err != nil {
		return nil, err
	}

	return &store.File{
		Size:         stat.Size(),
		RelativePath: relativePath,
		BasePath:     basePath,
	}, nil
}
