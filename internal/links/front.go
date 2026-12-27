package links

import (
	"io"
	"net/http"
	"sync/atomic"
)

// Front is what the door sees of a server: the links, and an answer to the question whether it is well.
type Front struct {
	http.Handler
	leaving atomic.Bool
}

// Leave tells the door to send nobody any more. Whoever still comes is helped as before.
func (f *Front) Leave() { f.leaving.Store(true) }

func (f *Front) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path != "/health":
		f.Handler.ServeHTTP(w, r)
	case f.leaving.Load():
		http.Error(w, "leaving", http.StatusServiceUnavailable)
	default:
		io.WriteString(w, "well\n")
	}
}
