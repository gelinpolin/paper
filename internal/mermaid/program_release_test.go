package mermaid

import "testing"

// The compiled Pele program is shared by open engines and released when the
// last engine closes; Close is idempotent and a later New works again.
func TestPeleProgramReleasedWithLastEngine(t *testing.T) {
	base := peleProgramRefs() // TestMain keeps one engine open for the suite.
	if base < 1 {
		t.Fatalf("baseline engine refs = %d, want >= 1", base)
	}
	e1, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if got := peleProgramRefs(); got != base+1 {
		t.Fatalf("refs after first New = %d, want %d", got, base+1)
	}
	e2, err := New()
	if err != nil {
		_ = e1.Close()
		t.Fatal(err)
	}
	if got := peleProgramRefs(); got != base+2 {
		t.Fatalf("refs after second New = %d, want %d", got, base+2)
	}
	if err := e1.Close(); err != nil {
		t.Fatal(err)
	}
	if err := e1.Close(); err != nil {
		t.Fatal(err)
	}
	if got := peleProgramRefs(); got != base+1 {
		t.Fatalf("refs after closing first twice = %d, want %d", got, base+1)
	}
	if err := e2.Close(); err != nil {
		t.Fatal(err)
	}
	if got := peleProgramRefs(); got != base {
		t.Fatalf("refs after closing both = %d, want %d", got, base)
	}
}

// With no other engine holding the cache, acquire/release drops the compiled
// program when the last reference is released, so the heap can reclaim it.
func TestPeleProgramCacheDropsProgramAtZeroRefs(t *testing.T) {
	peleCache.mu.Lock()
	program, savedErr, savedRefs := peleCache.program, peleCache.err, peleCache.refs
	peleCache.program, peleCache.err, peleCache.refs = program, nil, 0
	peleCache.mu.Unlock()
	t.Cleanup(func() {
		peleCache.mu.Lock()
		peleCache.program, peleCache.err, peleCache.refs = program, savedErr, savedRefs
		peleCache.mu.Unlock()
	})
	if program == nil {
		t.Fatal("test suite lost its compiled Pele program")
	}
	got, err := acquirePeleProgram()
	if err != nil || got != program {
		t.Fatalf("acquire = %v, %v; want cached program", got, err)
	}
	if peleProgramRefs() != 1 {
		t.Fatalf("refs after acquire = %d, want 1", peleProgramRefs())
	}
	releasePeleProgram()
	if peleProgramRefs() != 0 {
		t.Fatalf("refs after release = %d, want 0", peleProgramRefs())
	}
	peleCache.mu.Lock()
	cached := peleCache.program
	peleCache.mu.Unlock()
	if cached != nil {
		t.Fatal("compiled Pele program remained cached at zero refs")
	}
}
