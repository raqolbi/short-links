package door

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func pair(t *testing.T) (a, b *httptest.Server, d *Door) {
	named := func(name string) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, name) }))
		t.Cleanup(s.Close)
		return s
	}
	a, b = named("a"), named("b")
	d, err := New(a.URL, b.URL)
	if err != nil {
		t.Fatal(err)
	}
	return a, b, d
}

func visit(d *Door, method string) (int, string) {
	w := httptest.NewRecorder()
	d.ServeHTTP(w, httptest.NewRequest(method, "/x", strings.NewReader("")))
	body, _ := io.ReadAll(w.Body)
	return w.Code, string(body)
}

func TestInTurn(t *testing.T) {
	_, _, d := pair(t)
	got := map[string]int{}
	for range 10 {
		_, who := visit(d, "GET")
		got[who]++
	}
	if got["a"] != 5 || got["b"] != 5 {
		t.Errorf("%v", got)
	}
}

func TestAClosedServer(t *testing.T) {
	a, _, d := pair(t)
	a.CloseClientConnections()
	a.Close()
	count := func(method string) (failed int) {
		for range 10 {
			if code, _ := visit(d, method); code != http.StatusOK {
				failed++
			}
		}
		return failed
	}
	if n := count("GET"); n != 5 {
		t.Errorf("without trying again %d of 10 failed", n)
	}
	d.TryAgain = true
	if n := count("GET"); n != 0 {
		t.Errorf("with trying again %d of 10 failed", n)
	}
	if n := count("POST"); n != 5 {
		t.Errorf("a POST must not be sent twice, but %d of 10 failed", n)
	}
	go d.Watch(t.Context(), 10*time.Millisecond)
	time.Sleep(100 * time.Millisecond)
	if n := count("POST"); n != 0 {
		t.Errorf("after a look at the servers %d of 10 failed", n)
	}
}
