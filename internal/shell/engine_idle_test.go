package shell

import (
	"testing"
	"time"

	"github.com/gelinpolin/paper/internal/math"
	"github.com/gelinpolin/paper/internal/mermaid"
)

// waitClosed polls until the fake engine's Close has been observed.
func waitClosed(t *testing.T, name string, closed func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !closed() {
		if time.Now().After(deadline) {
			t.Fatalf("%s engine did not close while idle", name)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// An idle Mermaid worker closes its engine and keeps serving the cached SVG;
// a later new source loads a fresh engine lazily.
func TestDiagramLoaderUnloadsIdleEngineAndReloads(t *testing.T) {
	engines := []*fakeDiagramEngine{{}, {}}
	made := 0
	l := newDiagramLoader()
	l.setIdleAfter(20 * time.Millisecond)
	l.setEngineFactory(func() (mermaid.Engine, error) {
		e := engines[made]
		made++
		return e, nil
	})
	l.setPost(func() {})
	defer l.close()

	const source = "graph TD\nA-->B"
	l.beginFrame()
	if view := l.request(source, mermaid.Theme{}, "", 0); view.status != diagramLoading {
		t.Fatalf("first request = %+v, want loading", view)
	}
	l.endFrame()
	l.wait()
	if calls, _, _ := engines[0].snapshot(); calls != 1 {
		t.Fatalf("first engine renders = %d, want 1", calls)
	}
	l.beginFrame()
	if view := l.request(source, mermaid.Theme{}, "", 0); view.status != diagramReady {
		t.Fatalf("cached request = %+v, want ready", view)
	}
	l.endFrame()

	waitClosed(t, "mermaid", func() bool {
		_, _, closed := engines[0].snapshot()
		return closed
	})
	if made != 1 {
		t.Fatalf("engines created after idle unload = %d, want 1", made)
	}
	l.beginFrame()
	if view := l.request(source, mermaid.Theme{}, "", 0); view.status != diagramReady {
		t.Fatalf("cached request after idle = %+v, want ready", view)
	}
	l.endFrame()

	const next = "graph TD\nA-->C"
	l.beginFrame()
	if view := l.request(next, mermaid.Theme{}, "", 1); view.status != diagramLoading {
		t.Fatalf("new request after idle = %+v, want loading", view)
	}
	l.endFrame()
	l.wait()
	if made != 2 {
		t.Fatalf("engines created after new source = %d, want 2", made)
	}
	l.beginFrame()
	if view := l.request(next, mermaid.Theme{}, "", 1); view.status != diagramReady {
		t.Fatalf("new request after re-render = %+v, want ready", view)
	}
	l.endFrame()
}

// An idle math worker closes its engine and keeps serving cached layouts; a
// later new formula loads a fresh engine lazily.
func TestMathLoaderUnloadsIdleEngineAndReloads(t *testing.T) {
	engines := []*fakeMathEngine{{}, {}}
	made := 0
	l := newMathLoader()
	l.setIdleAfter(20 * time.Millisecond)
	l.setEngineFactory(func() (math.Engine, error) {
		e := engines[made]
		made++
		return e, nil
	})
	l.setPost(func() {})
	defer l.close()

	req := math.Request{Source: "x^2", Mode: math.Inline, Size: mathInlineSize}
	l.beginFrame()
	if view := l.request(req, 0); view.status != mathLoading {
		t.Fatalf("first request = %+v, want loading", view)
	}
	l.endFrame()
	l.wait()
	if calls, _, _ := engines[0].snapshot(); calls != 1 {
		t.Fatalf("first engine renders = %d, want 1", calls)
	}
	l.beginFrame()
	if view := l.request(req, 0); view.status != mathReady {
		t.Fatalf("cached request = %+v, want ready", view)
	}
	l.endFrame()

	waitClosed(t, "math", func() bool {
		_, _, closed := engines[0].snapshot()
		return closed
	})
	if made != 1 {
		t.Fatalf("engines created after idle unload = %d, want 1", made)
	}
	l.beginFrame()
	if view := l.request(req, 0); view.status != mathReady {
		t.Fatalf("cached request after idle = %+v, want ready", view)
	}
	l.endFrame()

	next := math.Request{Source: "y^2", Mode: math.Inline, Size: mathInlineSize}
	l.beginFrame()
	if view := l.request(next, 1); view.status != mathLoading {
		t.Fatalf("new request after idle = %+v, want loading", view)
	}
	l.endFrame()
	l.wait()
	if made != 2 {
		t.Fatalf("engines created after new formula = %d, want 2", made)
	}
	l.beginFrame()
	if view := l.request(next, 1); view.status != mathReady {
		t.Fatalf("new request after re-render = %+v, want ready", view)
	}
	l.endFrame()
}
