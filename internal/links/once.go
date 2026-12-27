package links

import "sync"

// Once asks the same question only one time if many want to know it at the same moment. The others wait for that answer.
// In a real program you take golang.org/x/sync/singleflight, which does the same.
type Once struct {
	mu   sync.Mutex
	busy map[string]*question
}

type question struct {
	done   chan struct{}
	target string
	err    error
}

func (o *Once) Do(code string, ask func() (string, error)) (string, error) {
	o.mu.Lock()
	if q, ok := o.busy[code]; ok {
		o.mu.Unlock()
		<-q.done
		return q.target, q.err
	}
	if o.busy == nil {
		o.busy = make(map[string]*question)
	}
	q := &question{done: make(chan struct{})}
	o.busy[code] = q
	o.mu.Unlock()

	q.target, q.err = ask()

	o.mu.Lock()
	delete(o.busy, code)
	o.mu.Unlock()
	close(q.done)
	return q.target, q.err
}
