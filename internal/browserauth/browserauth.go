// Package browserauth receives a live browser session token over loopback.
package browserauth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// Receive starts a one-time loopback endpoint and waits for a browser token.
// The token is kept only in memory and is never written to output.
func Receive(ctx context.Context, origin string, out io.Writer) (string, error) {
	if strings.TrimSpace(origin) == "" {
		return "", errors.New("browser origin is required")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("listen for browser authentication: %w", err)
	}
	defer listener.Close()

	nonce, err := newNonce()
	if err != nil {
		return "", err
	}
	tokenURL := "http://" + listener.Addr().String() + "/token?nonce=" + url.QueryEscape(nonce)
	tokens := make(chan string, 1)

	server := &http.Server{Handler: tokenHandler(origin, nonce, tokens)}
	go func() { _ = server.Serve(listener) }()
	defer server.Close()

	fmt.Fprintln(out, "Browser authentication required. In the signed-in Data-Bank browser Console, run:")
	fmt.Fprintf(out, "fetch(%q, {method: \"POST\", body: await window.Clerk.session.getToken()})\n", tokenURL)
	fmt.Fprintln(out, "Waiting for the browser session token...")

	select {
	case token := <-tokens:
		return token, nil
	case <-ctx.Done():
		return "", fmt.Errorf("wait for browser session token: %w", ctx.Err())
	}
}

func tokenHandler(origin, nonce string, tokens chan<- string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Access-Control-Allow-Origin", origin)
		writer.Header().Set("Vary", "Origin")
		if request.Method == http.MethodOptions {
			writer.Header().Set("Access-Control-Allow-Methods", http.MethodPost)
			writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		if request.Method != http.MethodPost || request.URL.Path != "/token" || request.URL.Query().Get("nonce") != nonce {
			http.NotFound(writer, request)
			return
		}
		defer request.Body.Close()
		body, err := io.ReadAll(http.MaxBytesReader(writer, request.Body, 16<<10))
		if err != nil {
			http.Error(writer, "read token", http.StatusBadRequest)
			return
		}
		token := strings.TrimSpace(string(body))
		if token == "" {
			http.Error(writer, "token is required", http.StatusBadRequest)
			return
		}
		select {
		case tokens <- token:
			writer.WriteHeader(http.StatusNoContent)
		default:
			http.Error(writer, "token already received", http.StatusConflict)
		}
	})
}

func newNonce() (string, error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate browser authentication nonce: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}
