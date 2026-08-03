package browserauth

import (
	"bytes"
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestReceiveAcceptsTokenFromConfiguredOrigin(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var output bytes.Buffer
	result := make(chan struct {
		token string
		err   error
	}, 1)
	go func() {
		token, err := Receive(ctx, "http://localhost:3000", &output)
		result <- struct {
			token string
			err   error
		}{token, err}
	}()

	var endpoint string
	deadline := time.Now().Add(time.Second)
	for endpoint == "" && time.Now().Before(deadline) {
		line := output.String()
		if start := strings.Index(line, "fetch(\""); start >= 0 {
			rest := line[start+7:]
			if end := strings.Index(rest, "\""); end >= 0 {
				endpoint = rest[:end]
			}
		}
		time.Sleep(time.Millisecond)
	}
	if endpoint == "" {
		t.Fatal("browser authentication endpoint was not announced")
	}

	request, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader("live-token"))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Origin", "http://localhost:3000")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("send token: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusNoContent)
	}

	got := <-result
	if got.err != nil || got.token != "live-token" {
		t.Fatalf("Receive = %q, %v", got.token, got.err)
	}
}
