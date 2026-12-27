// Package door stands in front of a number of servers and lets every visitor in at one that works.
package door

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
	"time"
)

// Door is a handler. TryAgain says whether a visitor who finds a closed server is brought to the next one.
type Door struct {
	TryAgain bool

	servers []*server
	turn    atomic.Uint64
	wire    *http.Transport
	proxy   httputil.ReverseProxy
}

type server struct {
	url  *url.URL
	well atomic.Bool
}

// New makes a door for servers such as "http://localhost:8081". They are all believed to be well at first.
func New(addresses ...string) (*Door, error) {
	d := &Door{wire: &http.Transport{MaxIdleConns: 1024, MaxIdleConnsPerHost: 1024, IdleConnTimeout: 30 * time.Second}}
	for _, address := range addresses {
		u, err := url.Parse(address)
		if err != nil {
			return nil, err
		}
		s := &server{url: u}
		s.well.Store(true)
		d.servers = append(d.servers, s)
	}
	d.proxy = httputil.ReverseProxy{
		Rewrite:   func(r *httputil.ProxyRequest) { r.SetXForwarded() },
		Transport: d,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
			http.Error(w, "nobody is home", http.StatusBadGateway)
		},
	}
	return d, nil
}

func (d *Door) ServeHTTP(w http.ResponseWriter, r *http.Request) { d.proxy.ServeHTTP(w, r) }

// RoundTrip brings one question to a server, and gives back its answer.
func (d *Door) RoundTrip(r *http.Request) (*http.Response, error) {
	err := errors.New("no server is well")
	first := d.turn.Add(1)
	for i := range uint64(len(d.servers)) {
		s := d.servers[(first+i)%uint64(len(d.servers))]
		if !s.well.Load() {
			continue
		}
		r.URL.Scheme, r.URL.Host = s.url.Scheme, s.url.Host
		var answer *http.Response
		if answer, err = d.wire.RoundTrip(r); err == nil {
			return answer, nil
		}
		// Opening a link twice does no harm. Making one twice does: maybe the first server had already done it.
		if !d.TryAgain || r.Method != http.MethodGet {
			return nil, err
		}
	}
	return nil, err
}

// Watch asks every server again and again whether it is well, until the context ends.
func (d *Door) Watch(ctx context.Context, every time.Duration) {
	client := &http.Client{Timeout: every}
	for tick := time.Tick(every); ; {
		for _, s := range d.servers {
			well := ask(ctx, client, s.url.JoinPath("health").String())
			if s.well.Swap(well) != well {
				slog.Info("server changed", "server", s.url.Host, "well", well)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick:
		}
	}
}

func ask(ctx context.Context, client *http.Client, address string) bool {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return false
	}
	answer, err := client.Do(r)
	if err != nil {
		return false
	}
	defer answer.Body.Close()
	io.Copy(io.Discard, answer.Body)
	return answer.StatusCode == http.StatusOK
}
