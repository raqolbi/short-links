package links

import (
	"context"
	"errors"
	"testing"
)

// known is a store with a fixed list of links.
type known map[string]string

func (k known) Add(_ context.Context, target string, _ int) (string, error) {
	k["new"] = target
	return "new", nil
}

func (k known) Find(_ context.Context, code string) (string, error) {
	if target, ok := k[code]; ok {
		return target, nil
	}
	return "", ErrUnknown
}

func TestTheCopyIsBehind(t *testing.T) {
	first, copy := known{"a": "from the first"}, known{"a": "from the copy"}
	links := WithCopy(first, copy)
	if target, _ := links.Find(t.Context(), "a"); target != "from the copy" {
		t.Errorf("a comes %s", target)
	}
	code, _ := links.Add(t.Context(), "brand new", 1)
	if len(copy) != 1 {
		t.Error("it wrote to the copy")
	}
	if target, err := links.Find(t.Context(), code); target != "brand new" || err != nil {
		t.Errorf("a new link: %q, %v", target, err)
	}
	if _, err := links.Find(t.Context(), "nobody"); !errors.Is(err, ErrUnknown) {
		t.Errorf("unknown to both: %v", err)
	}
}
