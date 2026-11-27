package jiraclient

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestRemoveWatcherCloudAndServer(t *testing.T) {
	cases := []struct {
		name, version, want string
	}{
		{"cloud", APIVersion3, "/rest/api/3/issue/K-1/watchers accountId=acc-1"},
		{"server", APIVersion2, "/rest/api/2/issue/K-1/watchers username=acc-1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := &recorder{}
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				rec.add(r)
				w.WriteHeader(http.StatusNoContent)
			}, func(cfg *Config) { cfg.APIVersion = tc.version })
			if err := c.RemoveWatcher(t.Context(), "K-1", " acc-1 "); err != nil {
				t.Fatal(err)
			}
			if err := c.RemoveWatcher(t.Context(), "K-1", " "); err == nil {
				t.Error("RemoveWatcher with no user = nil error")
			}
			reqs := rec.all()
			if len(reqs) != 1 || reqs[0].Method != http.MethodDelete || reqs[0].Path+" "+reqs[0].Query != tc.want {
				t.Errorf("requests = %+v, want one DELETE %s", reqs, tc.want)
			}
		})
	}
}

const testTransitions = `{"transitions":[
	{"id":"11","name":"Start","to":{"name":"In Progress","statusCategory":{"key":"indeterminate"}}},
	{"id":"31","name":"Finish","to":{"name":"Done","statusCategory":{"key":"done"}}}]}`

func transitionServer(t *testing.T) (*Client, *recorder) {
	t.Helper()
	rec := &recorder{}
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		rec.add(r)
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(testTransitions))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}, nil)
	return c, rec
}

func TestTransitionToCategory(t *testing.T) {
	c, rec := transitionServer(t)
	tr, err := c.TransitionToCategory(t.Context(), "K-1", CategoryToDo, CategoryInProgress)
	if err != nil || tr.ID != "11" {
		t.Fatalf("TransitionToCategory = %+v, %v; want the transition 11", tr, err)
	}
	reqs := rec.all()
	if len(reqs) != 2 || reqs[1].Method != http.MethodPost {
		t.Fatalf("requests = %+v; want one GET and one POST", reqs)
	}
	if got := reqs[1].Body["transition"]; got.(map[string]any)["id"] != "11" {
		t.Errorf("POST body = %v; want the transition 11", reqs[1].Body)
	}
}

func TestTransitionToCategoryNoMatch(t *testing.T) {
	c, rec := transitionServer(t)
	_, err := c.TransitionToCategory(t.Context(), "K-1", CategoryToDo)
	if !errors.Is(err, ErrNoTransition) {
		t.Fatalf("err = %v; want ErrNoTransition", err)
	}
	if reqs := rec.all(); len(reqs) != 1 || reqs[0].Method != http.MethodGet {
		t.Errorf("requests = %+v; want only the GET", reqs)
	}
	if _, err := c.TransitionToCategory(t.Context(), "K-1"); err == nil || errors.Is(err, ErrNoTransition) {
		t.Errorf("no categories: err = %v; want a request error", err)
	}
}

// countLimiter counts the calls of Wait and returns err.
type countLimiter struct {
	n   atomic.Int32
	err error
}

func (l *countLimiter) Wait(context.Context) error {
	l.n.Add(1)
	return l.err
}

func TestLimiterWaitsBeforeEachAttempt(t *testing.T) {
	lim := &countLimiter{}
	var calls atomic.Int32
	var agent atomic.Value
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		agent.Store(r.UserAgent())
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"accountId":"a"}`))
	}, func(cfg *Config) { cfg.Limiter = lim })
	if _, err := c.GetMyself(t.Context()); err != nil {
		t.Fatal(err)
	}
	if lim.n.Load() != 2 || calls.Load() != 2 {
		t.Errorf("waits = %d, requests = %d; want 2 and 2", lim.n.Load(), calls.Load())
	}
	if agent.Load() != DefaultUserAgent {
		t.Errorf("User-Agent = %v; want %s", agent.Load(), DefaultUserAgent)
	}
}

func TestLimiterErrorStopsTheRequest(t *testing.T) {
	lim := &countLimiter{err: context.DeadlineExceeded}
	var calls atomic.Int32
	var agent atomic.Value
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		agent.Store(r.UserAgent())
	}, func(cfg *Config) { cfg.Limiter, cfg.UserAgent = lim, "package-watcher" })
	if _, err := c.GetMyself(t.Context()); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v; want the limiter error", err)
	}
	if calls.Load() != 0 {
		t.Errorf("requests = %d; want none", calls.Load())
	}
	lim.err = nil
	if _, err := c.GetMyself(t.Context()); err != nil || agent.Load() != "package-watcher" {
		t.Errorf("err = %v, User-Agent = %v; want package-watcher", err, agent.Load())
	}
}
