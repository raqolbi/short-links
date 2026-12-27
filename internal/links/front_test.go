package links

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLeaving(t *testing.T) {
	front := &Front{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusFound) })}
	ask := func(path string) int {
		w := httptest.NewRecorder()
		front.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code
	}
	if ask("/health") != http.StatusOK || ask("/8fK2p9QxLm") != http.StatusFound {
		t.Error("it does not work before leaving")
	}
	front.Leave()
	if got := ask("/health"); got != http.StatusServiceUnavailable {
		t.Errorf("leaving, but /health says %d", got)
	}
	if got := ask("/8fK2p9QxLm"); got != http.StatusFound {
		t.Errorf("a visitor who still came got %d", got)
	}
}
