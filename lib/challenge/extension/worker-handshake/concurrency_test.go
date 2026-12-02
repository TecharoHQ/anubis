package workerhandshake

import (
	"context"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TecharoHQ/anubis/lib/challenge"
	"github.com/TecharoHQ/anubis/lib/store"
	"github.com/TecharoHQ/anubis/lib/store/memory"
	"github.com/google/uuid"
)

type blockedIssuanceStore struct {
	store.Interface
	key              string
	entered, release chan struct{}
	once             sync.Once
}

func TestConcurrentFirstRenderKeepsHandshake(t *testing.T) {
	impl := &Impl{}
	if err := impl.Setup(http.NewServeMux(), memory.New(t.Context())); err != nil {
		t.Fatal(err)
	}
	ch := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	outputs := make(chan string, 20)
	var workers sync.WaitGroup
	for range 20 {
		workers.Go(func() {
			var head strings.Builder
			if err := impl.Head(httptest.NewRequest("GET", "/", nil), ch).Render(t.Context(), &head); err != nil {
				t.Error(err)
				return
			}
			outputs <- head.String()
		})
	}
	workers.Wait()
	close(outputs)
	var first string
	for output := range outputs {
		if first == "" {
			first = output
		}
		if output != first {
			t.Fatal("concurrent issuance changed nonce")
		}
	}
	if first == "" {
		t.Fatal("no bootstrap was rendered")
	}
}

func (s *blockedIssuanceStore) Get(ctx context.Context, key string) ([]byte, error) {
	if key == s.key {
		s.once.Do(func() { close(s.entered) })
		select {
		case <-s.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return s.Interface.Get(ctx, key)
}

func TestUnrelatedChallengeIssuanceDoesNotBlock(t *testing.T) {
	first := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	second := &challenge.Challenge{ID: uuid.NewString(), IssuedAt: time.Now()}
	for sha256.Sum256([]byte(first.ID))[0] == sha256.Sum256([]byte(second.ID))[0] {
		second.ID = uuid.NewString()
	}
	st := &blockedIssuanceStore{Interface: memory.New(t.Context()), key: statePrefix + first.ID, entered: make(chan struct{}), release: make(chan struct{})}
	impl := &Impl{}
	if err := impl.Setup(http.NewServeMux(), st); err != nil {
		t.Fatal(err)
	}
	firstDone := make(chan error, 1)
	go func() {
		firstDone <- impl.Head(httptest.NewRequest("GET", "/", nil), first).Render(t.Context(), io.Discard)
	}()
	defer func() {
		close(st.release)
		if err := <-firstDone; err != nil {
			t.Error(err)
		}
	}()
	<-st.entered
	secondDone := make(chan error, 1)
	go func() {
		secondDone <- impl.Head(httptest.NewRequest("GET", "/", nil), second).Render(t.Context(), io.Discard)
	}()
	select {
	case err := <-secondDone:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("unrelated challenge blocked behind another challenge's store operation")
	}
}
