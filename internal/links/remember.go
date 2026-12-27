package links

import (
	"context"
	"time"
)

// Links is what the service needs: somewhere to keep links, and to find them again.
type Links interface {
	Add(ctx context.Context, target string, shop int) (string, error)
	Find(ctx context.Context, code string) (string, error)
}

// Remember puts a cache in front of a store.
func Remember(store Links, cache *Cache) Links {
	return &remembering{Links: store, cache: cache}
}

type remembering struct {
	Links
	cache *Cache
	once  Once
}

func (r *remembering) Find(ctx context.Context, code string) (string, error) {
	if target, ok := r.cache.Get(code); ok {
		return target, nil
	}
	target, err := r.once.Do(code, func() (string, error) {
		// Others may be waiting for this answer too, so it goes on if the first visitor leaves.
		ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer stop()
		return r.Links.Find(ctx, code)
	})
	if err != nil {
		return "", err
	}
	r.cache.Put(code, target)
	return target, nil
}
