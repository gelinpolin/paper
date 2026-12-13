package recovery

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui/editor"
)

// testDoc returns a buffer with an unsaved edit, its file, and its key.
func testDoc(t *testing.T) (*editor.Buffer, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("saved"), 0o644); err != nil {
		t.Fatal(err)
	}
	buf := editor.NewBuffer("saved")
	buf.Edit(editor.Edit{Start: 0, End: 0, Text: "draft "})
	return buf, path, Key(path)
}

// shortKeeper is a keeper with the shortest timings the existing keeper tests
// use, over any store the keeper can write to.
func shortKeeper(store copyStore, buf *editor.Buffer, path, key string) *Keeper {
	k := newKeeper(store, key, buf, path)
	k.tick, k.quiet, k.maxWait = time.Millisecond, 0, time.Millisecond
	return k
}

// blockingStore holds every write open until release is closed.
type blockingStore struct {
	*Store
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *blockingStore) Save(key string, text []byte, e Entry) error {
	b.once.Do(func() { close(b.started) })
	<-b.release
	return b.Store.Save(key, text, e)
}

// TestDiscardWaitsForInflightWrite interleaves a successful save's Discard
// with a write that is already under way. Discard must return only after the
// write finished, and must leave no copy for the saved version.
func TestDiscardWaitsForInflightWrite(t *testing.T) {
	buf, path, key := testDoc(t)
	real, _ := tempStore(t)
	store := &blockingStore{Store: real, started: make(chan struct{}), release: make(chan struct{})}
	k := shortKeeper(store, buf, path, key)
	k.Start()
	defer k.Stop()

	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(store.release) })

	select {
	case <-store.started:
	case <-time.After(3 * time.Second):
		t.Fatal("the keeper did not start a write")
	}

	discarded := make(chan struct{})
	go func() {
		k.Discard()
		close(discarded)
	}()

	// Discard must wait for the write it overlaps; returning now would let
	// the write land after the copy was removed.
	select {
	case <-discarded:
		t.Fatal("Discard returned while a write was in flight")
	case <-time.After(100 * time.Millisecond):
	}

	releaseOnce.Do(func() { close(store.release) })
	select {
	case <-discarded:
	case <-time.After(3 * time.Second):
		t.Fatal("Discard did not return after the write finished")
	}
	if _, _, ok := real.Load(key); ok {
		t.Fatal("a copy survived a save that overlapped a write")
	}

	// Several more ticks must not rewrite the saved version.
	time.Sleep(30 * time.Millisecond)
	if _, _, ok := real.Load(key); ok {
		t.Fatal("the keeper rewrote a copy after the save")
	}

	// A later edit is still recovered: the keeper is not stuck.
	buf.Edit(editor.Edit{Start: 0, End: 0, Text: "later "})
	waitFor(t, func() bool {
		text, _, ok := real.Load(key)
		return ok && string(text) == "later draft saved"
	}, "a copy of the later edit")
}

// failingStore fails every write and counts the attempts.
type failingStore struct {
	mu    sync.Mutex
	saves int
	err   error
}

func (f *failingStore) Save(string, []byte, Entry) error {
	f.mu.Lock()
	f.saves++
	f.mu.Unlock()
	return f.err
}

func (f *failingStore) Remove(string) error { return nil }

func (f *failingStore) saveCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.saves
}

// TestKeeperReportsFailuresAndKeepsRunning checks that a failed write is
// reported without ending the keeper, and that Stop stops the reports.
func TestKeeperReportsFailuresAndKeepsRunning(t *testing.T) {
	buf, path, key := testDoc(t)
	store := &failingStore{err: errors.New("disk full")}
	k := shortKeeper(store, buf, path, key)

	errs := make(chan error, 1)
	var mu sync.Mutex
	reported := 0
	k.OnError(func(err error) {
		mu.Lock()
		reported++
		mu.Unlock()
		select {
		case errs <- err:
		default:
		}
	})
	k.Start()

	select {
	case err := <-errs:
		if err == nil || err.Error() != "disk full" {
			t.Fatalf("reported %v, want the store's error", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a failing save was not reported")
	}

	select {
	case <-errs:
	case <-time.After(3 * time.Second):
		t.Fatal("the keeper stopped after a failed save")
	}
	if got := store.saveCount(); got < 2 {
		t.Fatalf("%d write attempts, want the keeper to keep trying", got)
	}

	k.Stop()
	mu.Lock()
	after := reported
	mu.Unlock()
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	final := reported
	mu.Unlock()
	if final != after {
		t.Fatalf("the callback ran %d more times after Stop", final-after)
	}
}

// countingStore counts successful writes.
type countingStore struct {
	*Store
	mu    sync.Mutex
	saves int
}

func (c *countingStore) Save(key string, text []byte, e Entry) error {
	err := c.Store.Save(key, text, e)
	c.mu.Lock()
	c.saves++
	c.mu.Unlock()
	return err
}

func (c *countingStore) saveCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saves
}

// TestStopBeforeStart checks that Stop never waits for a goroutine that was
// never started, and that a second Stop is safe.
func TestStopBeforeStart(t *testing.T) {
	buf, path, key := testDoc(t)
	s, _ := tempStore(t)
	k := newKeeper(s, key, buf, path)

	done := make(chan struct{})
	go func() {
		k.Stop()
		k.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop before Start deadlocked")
	}

	// Start after Stop is a no-op, so another Stop returns at once too.
	k.Start()
	k.Stop()
}

// TestStopWaitsForInflightWrite checks that Stop returns only after a write
// already under way has finished, so nothing is written after it returns.
func TestStopWaitsForInflightWrite(t *testing.T) {
	buf, path, key := testDoc(t)
	real, _ := tempStore(t)
	store := &blockingStore{Store: real, started: make(chan struct{}), release: make(chan struct{})}
	k := shortKeeper(store, buf, path, key)
	k.Start()
	defer k.Stop()

	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(store.release) })

	select {
	case <-store.started:
	case <-time.After(3 * time.Second):
		t.Fatal("the keeper did not start a write")
	}

	stopped := make(chan struct{})
	go func() {
		k.Stop()
		close(stopped)
	}()

	select {
	case <-stopped:
		t.Fatal("Stop returned while a write was in flight")
	case <-time.After(100 * time.Millisecond):
	}

	releaseOnce.Do(func() { close(store.release) })
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("Stop did not return after the write finished")
	}
}

// TestConcurrentStops checks that two Stops may run at once without a panic,
// and that nothing is written after they return.
func TestConcurrentStops(t *testing.T) {
	buf, path, key := testDoc(t)
	real, _ := tempStore(t)
	store := &countingStore{Store: real}
	k := shortKeeper(store, buf, path, key)
	k.Start()
	waitFor(t, func() bool {
		_, _, ok := real.Load(key)
		return ok
	}, "a written copy")

	var wg sync.WaitGroup
	wg.Add(2)
	for range 2 {
		go func() {
			defer wg.Done()
			k.Stop()
		}()
	}
	wg.Wait()
	k.Stop() // a further Stop is safe

	saves := store.saveCount()
	time.Sleep(30 * time.Millisecond)
	if got := store.saveCount(); got != saves {
		t.Fatalf("the keeper wrote %d times after Stop", got-saves)
	}
}
