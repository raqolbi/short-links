package load

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is a browser without a cache that does not follow a redirect: we want to measure our own service.
func Client() *http.Client {
	return &http.Client{
		Timeout:       10 * time.Second,
		Transport:     &http.Transport{MaxIdleConns: 4096, MaxIdleConnsPerHost: 4096, IdleConnTimeout: 30 * time.Second},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Get opens a link. Anything but a redirect is a failure.
func Get(ctx context.Context, client *http.Client, url string) error {
	return send(ctx, client, http.MethodGet, url, "", http.StatusFound)
}

// Post makes a link.
func Post(ctx context.Context, client *http.Client, url, body string) error {
	return send(ctx, client, http.MethodPost, url, body, http.StatusCreated)
}

func send(ctx context.Context, client *http.Client, method, url, body string, want int) error {
	ask, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		return err
	}
	answer, err := client.Do(ask)
	if err != nil {
		return err
	}
	defer answer.Body.Close()
	io.Copy(io.Discard, answer.Body)
	if answer.StatusCode != want {
		return fmt.Errorf("%s %s: %s", method, url, answer.Status)
	}
	return nil
}
