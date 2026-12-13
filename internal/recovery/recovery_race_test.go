package recovery

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui/editor"
)

// TestKeeperDiscardRace calls Discard, as a save does, while the keeper ticks.
// Before the fix it is a data race: Discard wrote wrote/writtenVersion on the
// UI goroutine while run read and wrote them on the keeper goroutine.
func TestKeeperDiscardRace(t *testing.T) {
	s, _ := tempStore(t)
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("saved"), 0o644); err != nil {
		t.Fatal(err)
	}
	buf := editor.NewBuffer("saved")
	buf.Edit(editor.Edit{Start: 0, End: 0, Text: "draft "})
	key := Key(path)
	k := NewKeeper(s, key, buf, path)
	k.tick, k.quiet, k.maxWait = time.Millisecond, 0, time.Millisecond
	k.Start()
	defer k.Stop()

	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				k.Discard()
			}
		}
	}()

	time.Sleep(250 * time.Millisecond)
	close(stop)
	wg.Wait()
}
