package links

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestVisitsAreCounted(t *testing.T) {
	store := open(t)
	opened := new(Opened)
	codes, err := store.Fill(t.Context(), 3)
	if err != nil {
		t.Fatal(err)
	}
	service := httptest.NewServer(Handler(Counting(Remember(store, NewCache(10, time.Minute)), opened)))
	defer service.Close()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	var visitors sync.WaitGroup
	for i := range 90 {
		visitors.Go(func() {
			answer, err := client.Get(service.URL + "/" + codes[i%2])
			if err != nil {
				t.Error(err)
				return
			}
			answer.Body.Close()
		})
	}
	visitors.Wait()
	opened.Last(store)
	opened.Last(store) // nothing left, so nothing is added twice
	for i, want := range []int64{45, 45, 0} {
		if times, err := store.TimesOpened(t.Context(), codes[i]); err != nil || times != want {
			t.Errorf("link %d was opened %d times, %v", i, times, err)
		}
	}
}

func TestVisitsAreKeptIfTheDatabaseIsAway(t *testing.T) {
	store := open(t)
	opened := new(Opened)
	opened.Count("AAAAAAAAAA")
	away, err := Open(t.Context(), store.db.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	away.Close()
	opened.Last(away)
	opened.Count("AAAAAAAAAA")
	opened.Last(store)
	if times, _ := store.TimesOpened(t.Context(), "AAAAAAAAAA"); times != 2 {
		t.Errorf("opened %d times", times)
	}
}

func TestEveryLinkGetsAJob(t *testing.T) {
	store := open(t)
	if _, ok, err := store.Take(t.Context(), time.Minute); ok || err != nil {
		t.Fatalf("a job without a link: %v, %v", ok, err)
	}
	code, err := store.Add(t.Context(), "https://receipts.example/1", 1)
	if err != nil {
		t.Fatal(err)
	}
	job, ok, err := store.Take(t.Context(), 100*time.Millisecond)
	if !ok || err != nil || job.Code != code || job.Target != "https://receipts.example/1" || job.Tries != 1 {
		t.Fatalf("%+v, %v, %v", job, ok, err)
	}
	if _, ok, _ := store.Take(t.Context(), time.Minute); ok {
		t.Error("two workers have the same job")
	}
	time.Sleep(150 * time.Millisecond)
	if job, ok, _ = store.Take(t.Context(), time.Minute); !ok || job.Tries != 2 {
		t.Errorf("the first worker never came back, and nobody took over: %+v", job)
	}
	if err := store.Done(t.Context(), job); err != nil {
		t.Error(err)
	}
}

func TestAFailedJobComesBack(t *testing.T) {
	store := open(t)
	store.Add(t.Context(), "https://receipts.example/1", 1)
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	tries := 0
	store.Work(ctx, 50*time.Millisecond, func(context.Context, Job) error {
		if tries++; tries < 3 {
			return errors.New("not now")
		}
		time.AfterFunc(200*time.Millisecond, stop)
		return nil
	})
	if tries != 3 {
		t.Errorf("tried %d times", tries)
	}
}
