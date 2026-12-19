package mermaid

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

var testEngine Engine

func TestMain(m *testing.M) {
	var err error
	testEngine, err = New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "mermaid test engine:", err)
		os.Exit(1)
	}
	code := m.Run()
	_ = testEngine.Close()
	os.Exit(code)
}

const flowSource = `flowchart TD
  A[Start] --> B{Is it?}
  B -- Yes --> C[OK]
  B -- No --> D[End]`

const cjkFlowSource = `flowchart LR
  用户[用户] -->|提交| 网关[API 网关]
  网关 --> 数据库[(数据库)]`

type diagramFixture struct {
	name     string
	source   string
	wantKind string
	wantText string
}

var diagramFixtures = []diagramFixture{
	{
		name:     "flowchart",
		source:   flowSource,
		wantKind: "flowchart",
		wantText: "Start",
	},
	{
		name: "sequence",
		source: `sequenceDiagram
  Alice->>John: Hello John, how are you?
  John-->>Alice: Great!`,
		wantKind: "sequence",
		wantText: "Hello John",
	},
	{
		name: "class",
		source: `classDiagram
  Animal <|-- Duck
  Animal : +int age
  Animal: +isMammal()
  class Duck{
    +String beakColor
    +swim()
  }`,
		wantKind: "class",
		wantText: "Animal",
	},
	{
		name: "state",
		source: `stateDiagram-v2
  [*] --> Still
  Still --> Moving
  Moving --> Still
  Moving --> Crash
  Crash --> [*]`,
		wantKind: "state",
		wantText: "Still",
	},
	{
		name: "er",
		source: `erDiagram
  CUSTOMER ||--o{ ORDER : places
  ORDER ||--|{ LINE-ITEM : contains
  CUSTOMER }|..|{ DELIVERY-ADDRESS : uses`,
		wantKind: "er",
		wantText: "CUSTOMER",
	},
	{
		name: "pie",
		source: `pie title Pets adopted by volunteers
  "Dogs" : 386
  "Cats" : 85
  "Rats" : 15`,
		wantKind: "pie",
		wantText: "Dogs",
	},
	{
		name: "gantt",
		source: `gantt
  title A Gantt Diagram
  dateFormat YYYY-MM-DD
  section Section
  A task :a1, 2024-01-01, 30d
  Another task :after a1, 20d`,
		wantKind: "gantt",
		wantText: "A task",
	},
	{
		name: "mindmap",
		source: `mindmap
  root((mindmap))
    Origins
      Long history
      Popularisation
    Research`,
		wantKind: "mindmap",
		wantText: "Origins",
	},
	{
		name: "journey",
		source: `journey
  title My working day
  section Go to work
    Make tea: 5: Me
    Go upstairs: 3: Me
  section Work
    Do work: 1: Me, Cat`,
		wantKind: "journey",
		wantText: "My working day",
	},
	{
		name: "gitGraph",
		source: `gitGraph
  commit id: "initial"
  branch develop
  checkout develop
  commit id: "feature"
  checkout main
  merge develop`,
		wantKind: "gitGraph",
		wantText: "initial",
	},
	{
		name: "timeline",
		source: `timeline
  title History of social media
  2002 : LinkedIn
  2004 : Facebook
  2006 : Twitter`,
		wantKind: "timeline",
		wantText: "LinkedIn",
	},
	{
		name: "quadrant",
		source: `quadrantChart
  title Reach and engagement
  x-axis Low Reach --> High Reach
  y-axis Low Engagement --> High Engagement
  quadrant-1 We should expand
  quadrant-2 Need to promote
  quadrant-3 Re-evaluate
  quadrant-4 May be improved
  Campaign A: [0.3, 0.6]
  Campaign B: [0.45, 0.23]`,
		wantKind: "quadrantChart",
		wantText: "Campaign A",
	},
	{
		name:     "CJK flowchart",
		source:   cjkFlowSource,
		wantKind: "flowchart",
		wantText: "用户",
	},
}

func TestRenderDiagramFamilies(t *testing.T) {
	for _, fixture := range diagramFixtures {
		t.Run(fixture.name, func(t *testing.T) {
			result := renderOK(t, Request{
				Source: fixture.source,
				Theme:  Theme{},
			})
			if result.Kind != fixture.wantKind {
				t.Errorf("Kind = %q, want %q", result.Kind, fixture.wantKind)
			}
			if fixture.wantText != "" && !strings.Contains(string(result.Data), fixture.wantText) {
				t.Errorf("output does not contain %q", fixture.wantText)
			}
		})
	}
}

func TestCJKFlowchartMeasurements(t *testing.T) {
	result := renderOK(t, Request{Source: cjkFlowSource})
	if result.Width <= 0 || result.Height <= 0 {
		t.Fatalf("dimensions = %vx%v", result.Width, result.Height)
	}
	// Pele's default measurement must handle CJK without a font dependency.
	if result.Width < 100 {
		t.Errorf("CJK flowchart width = %v, unexpectedly narrow", result.Width)
	}
	svg := string(result.Data)
	for _, label := range []string{"用户", "API 网关", "数据库"} {
		if !strings.Contains(svg, label) {
			t.Errorf("CJK flowchart output is missing label %q", label)
		}
	}
}

func TestThemeInjection(t *testing.T) {
	light := renderOK(t, Request{Source: flowSource, Theme: Theme{}})
	dark := renderOK(t, Request{Source: flowSource, Theme: Theme{Dark: true}})

	lightStyle := rootStyle(t, light.Data)
	darkStyle := rootStyle(t, dark.Data)

	for _, want := range []string{
		"--pele-bg:#ffffff;",
		"--pele-fg:#1f1f1f;",
		"--pele-muted:#6e6e6e;",
		"--pele-line:#1f1f1f;",
		"--pele-surface:#f3f3f3;",
		"--pele-surface-alt:#e6e6e6;",
	} {
		if !strings.Contains(lightStyle, want) {
			t.Errorf("light root style missing %q: %s", want, lightStyle)
		}
	}
	for _, want := range []string{
		"--pele-bg:#1b1b1f;",
		"--pele-fg:#e6e6e6;",
		"--pele-muted:#a0a0a0;",
		"--pele-line:#c9c9c9;",
		"--pele-surface:#26262b;",
		"--pele-surface-alt:#303038;",
	} {
		if !strings.Contains(darkStyle, want) {
			t.Errorf("dark root style missing %q: %s", want, darkStyle)
		}
	}
	if bytes.Equal(light.Data, dark.Data) {
		t.Error("light and dark output are identical")
	}
}

func TestExplicitThemeAndFont(t *testing.T) {
	result := renderOK(t, Request{
		Source:     flowSource,
		FontFamily: "Inter, sans-serif",
		Theme: Theme{
			Background: "#101010",
			Foreground: "#f0f0f0",
			Accent:     "#ff6600",
		},
	})
	style := rootStyle(t, result.Data)
	for _, want := range []string{
		"--pele-bg:#101010;",
		"--pele-fg:#f0f0f0;",
		"--pele-accent:#ff6600;",
		"--pele-font:Inter, sans-serif;",
	} {
		if !strings.Contains(style, want) {
			t.Errorf("root style missing %q: %s", want, style)
		}
	}
}

func TestMalformedSource(t *testing.T) {
	_, err := testEngine.Render(context.Background(), Request{
		Source: "flowchart TD\n  A -->",
	})
	var renderErr *RenderError
	if !errors.As(err, &renderErr) {
		t.Fatalf("error = %v (%T), want *RenderError", err, err)
	}
	if renderErr.Code != CodeSyntax {
		t.Errorf("Code = %q, want %q", renderErr.Code, CodeSyntax)
	}
	if renderErr.Line <= 0 {
		t.Errorf("Line = %d, want > 0", renderErr.Line)
	}
	if renderErr.Column <= 0 {
		t.Errorf("Column = %d, want > 0", renderErr.Column)
	}
	if renderErr.Message == "" {
		t.Error("Message is empty")
	}
}

func TestUnsupportedDiagram(t *testing.T) {
	_, err := testEngine.Render(context.Background(), Request{
		Source: "this is not a diagram at all",
	})
	var renderErr *RenderError
	if !errors.As(err, &renderErr) {
		t.Fatalf("error = %v (%T), want *RenderError", err, err)
	}
	if renderErr.Code != CodeUnsupportedDiagram {
		t.Errorf("Code = %q, want %q", renderErr.Code, CodeUnsupportedDiagram)
	}
}

func TestLimits(t *testing.T) {
	tests := []struct {
		name string
		req  Request
	}{
		{
			name: "source bytes",
			req:  Request{Source: flowSource, Limits: Limits{MaxSourceBytes: 16}},
		},
		{
			name: "output bytes",
			req:  Request{Source: flowSource, Limits: Limits{MaxOutputBytes: 256}},
		},
		{
			name: "pixels",
			req:  Request{Source: flowSource, Limits: Limits{MaxPixels: 16}},
		},
		{
			name: "edges",
			req: Request{
				Source: "flowchart LR\n  A --> B\n  B --> C\n  C --> D\n  D --> E",
				Limits: Limits{MaxEdges: 1},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := testEngine.Render(context.Background(), test.req)
			var renderErr *RenderError
			if !errors.As(err, &renderErr) {
				t.Fatalf("error = %v (%T), want *RenderError", err, err)
			}
			if renderErr.Code != CodeTooLarge {
				t.Errorf("Code = %q, want %q", renderErr.Code, CodeTooLarge)
			}
		})
	}
}

func TestPNGReserved(t *testing.T) {
	_, err := testEngine.Render(context.Background(), Request{
		Source: flowSource,
		Format: PNG,
	})
	var renderErr *RenderError
	if !errors.As(err, &renderErr) {
		t.Fatalf("error = %v (%T), want *RenderError", err, err)
	}
	if renderErr.Code != CodeUnsupportedFormat {
		t.Errorf("Code = %q, want %q", renderErr.Code, CodeUnsupportedFormat)
	}
}

func TestCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := testEngine.Render(ctx, Request{Source: flowSource})
	var renderErr *RenderError
	if !errors.As(err, &renderErr) {
		t.Fatalf("error = %v (%T), want *RenderError", err, err)
	}
	if renderErr.Code != CodeTimeout {
		t.Errorf("Code = %q, want %q", renderErr.Code, CodeTimeout)
	}
}

// TestTimeoutAndRecovery forces a watchdog interrupt with a graph that takes
// far longer than the timeout, then proves the next render recreates the
// runtime instead of reusing the interrupted one. It also gives the reload path
// a tiny budget: bundle evaluation after a discard is covered by the same
// watchdog and must fail as a timeout, not succeed after a full reload.
func TestTimeoutAndRecovery(t *testing.T) {
	large := largeFlowchart(1000)
	start := time.Now()
	_, err := testEngine.Render(context.Background(), Request{
		Source: large,
		Limits: Limits{Timeout: 20 * time.Millisecond},
	})
	elapsed := time.Since(start)

	var renderErr *RenderError
	if !errors.As(err, &renderErr) {
		t.Fatalf("error = %v (%T), want *RenderError", err, err)
	}
	if renderErr.Code != CodeTimeout {
		t.Fatalf("Code = %q, want %q", renderErr.Code, CodeTimeout)
	}
	if elapsed > 2*time.Second {
		t.Errorf("timeout render took %v, watchdog did not interrupt promptly", elapsed)
	}
	if runtimeLive(testEngine) {
		t.Fatal("runtime is still live after a timeout")
	}

	// Use the large source again so the call cannot slip through even on a
	// host where the tiny load budget is met; the render phase would time out
	// too. The elapsed bound proves no bundle recompilation occurred.
	start = time.Now()
	_, err = testEngine.Render(context.Background(), Request{
		Source: large,
		Limits: Limits{Timeout: time.Millisecond},
	})
	reloadElapsed := time.Since(start)
	if !errors.As(err, &renderErr) || renderErr.Code != CodeTimeout {
		t.Fatalf("post-timeout tiny-budget error = %v, want timeout", err)
	}
	if reloadElapsed > 100*time.Millisecond {
		t.Errorf("post-timeout tiny-budget render took %v; it recompiled the bundle instead of using the cached program", reloadElapsed)
	}
	if runtimeLive(testEngine) {
		t.Fatal("runtime is still live after a reload timeout")
	}

	result := renderOK(t, Request{Source: flowSource})
	if result.Kind != "flowchart" {
		t.Errorf("recovery render Kind = %q, want flowchart", result.Kind)
	}
	if !runtimeLive(testEngine) {
		t.Fatal("runtime was not recreated by the recovery render")
	}
}

// TestContextCancellationDuringRender cancels while Pele is running rather than
// before the call starts.
func TestContextCancellationDuringRender(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := testEngine.Render(ctx, Request{Source: largeFlowchart(1000)})
	elapsed := time.Since(start)

	var renderErr *RenderError
	if !errors.As(err, &renderErr) {
		t.Fatalf("error = %v (%T), want *RenderError", err, err)
	}
	if renderErr.Code != CodeTimeout {
		t.Fatalf("Code = %q, want %q", renderErr.Code, CodeTimeout)
	}
	if elapsed > 2*time.Second {
		t.Errorf("canceled render took %v, watchdog did not interrupt promptly", elapsed)
	}
	if runtimeLive(testEngine) {
		t.Fatal("runtime is still live after cancellation")
	}

	result := renderOK(t, Request{Source: flowSource})
	if result.Kind != "flowchart" {
		t.Errorf("recovery Kind = %q, want flowchart", result.Kind)
	}
}

func TestHostileInput(t *testing.T) {
	sources := []struct {
		name   string
		source string
	}{
		{
			name: "script and img labels",
			source: `flowchart LR
  A["<script>alert(1)</script>"] --> B["<img src=x onload=alert(1)>"]`,
		},
		{
			name: "foreignObject label",
			source: `flowchart LR
  A["<foreignObject><body>hi</body></foreignObject>"] --> B`,
		},
		{
			name: "image href label",
			source: `flowchart LR
  A["<image href='https://evil.test/x.png'>"] --> B`,
		},
		{
			name: "javascript click",
			source: `flowchart LR
  A[Click] --> B
  click A "javascript:alert(1)"`,
		},
		{
			name: "href click",
			source: `flowchart LR
  A[Text] --> B
  click A href "https://evil.test/"`,
		},
		{
			name: "url label",
			source: `flowchart LR
  A["url(https://evil.test/x.svg)"] --> B`,
		},
		{
			name: "javascript label",
			source: `flowchart LR
  A["javascript:alert(1)"] --> B`,
		},
		{
			name: "onload label",
			source: `flowchart LR
  A["<img onload=alert(1) src=x>"] --> B`,
		},
		{
			name: "themeCSS injection",
			source: `%%{init: {"themeCSS": ".x{background:url(https://evil.test/x)}"}}%%
flowchart LR
  A --> B`,
		},
		{
			name: "classDef url injection",
			source: `flowchart LR
  A --> B
  classDef evil fill:url(https://evil.test/x.svg),stroke:red
  class A evil`,
		},
		{
			name: "style url injection",
			source: `flowchart LR
  A --> B
  style A fill:url(https://evil.test/x.svg),stroke:red`,
		},
		{
			name: "anchor label",
			source: `flowchart LR
  A["<a href='https://evil.test'>x</a>"] --> B`,
		},
	}

	for _, test := range sources {
		t.Run(test.name, func(t *testing.T) {
			result, err := testEngine.Render(context.Background(), Request{Source: test.source})
			if err != nil {
				var renderErr *RenderError
				if !errors.As(err, &renderErr) {
					t.Fatalf("error = %v (%T), want *RenderError", err, err)
				}
				// A rejected hostile source is safe: no SVG was produced.
				return
			}
			assertSafeSVG(t, result.Data)

			lower := strings.ToLower(string(result.Data))
			for _, marker := range []string{
				"<script", "<foreignobject", "<image", "<iframe", "<object", "<embed",
			} {
				if strings.Contains(lower, marker) {
					t.Errorf("SVG contains executable element %q", marker)
				}
			}
		})
	}
}

func TestMaxWidth(t *testing.T) {
	var gantt diagramFixture
	for _, fixture := range diagramFixtures {
		if fixture.name == "gantt" {
			gantt = fixture
			break
		}
	}
	if gantt.source == "" {
		t.Fatal("gantt fixture not found")
	}

	defaultWidth := renderOK(t, Request{Source: gantt.source})
	if defaultWidth.Width > float32(effectiveMaxWidth(0)+1) {
		t.Errorf("default gantt width = %v, want <= %d", defaultWidth.Width, effectiveMaxWidth(0))
	}

	narrow := renderOK(t, Request{Source: gantt.source, MaxWidth: 400})
	if narrow.Width > 400 {
		t.Errorf("narrow gantt width = %v, want <= 400", narrow.Width)
	}
	if narrow.Width >= defaultWidth.Width {
		t.Errorf("MaxWidth 400 did not narrow the diagram: %v >= %v", narrow.Width, defaultWidth.Width)
	}

	negative := renderOK(t, Request{Source: gantt.source, MaxWidth: -1})
	if negative.Width != defaultWidth.Width {
		t.Errorf("negative MaxWidth width = %v, want default %v", negative.Width, defaultWidth.Width)
	}
}

func TestFormatString(t *testing.T) {
	tests := []struct {
		format Format
		want   string
	}{
		{SVG, "svg"},
		{PNG, "png"},
		{Format(9), "Format(9)"},
	}
	for _, test := range tests {
		if got := test.format.String(); got != test.want {
			t.Errorf("Format(%d).String() = %q, want %q", test.format, got, test.want)
		}
	}
}

func TestNilContext(t *testing.T) {
	result, err := testEngine.Render(nil, Request{Source: flowSource})
	if err != nil {
		t.Fatalf("Render(nil): %v", err)
	}
	if result.Kind != "flowchart" {
		t.Errorf("Kind = %q, want flowchart", result.Kind)
	}
}

func TestUnknownFormat(t *testing.T) {
	_, err := testEngine.Render(context.Background(), Request{
		Source: flowSource,
		Format: Format(99),
	})
	var renderErr *RenderError
	if !errors.As(err, &renderErr) {
		t.Fatalf("error = %v (%T), want *RenderError", err, err)
	}
	if renderErr.Code != CodeUnsupportedFormat {
		t.Errorf("Code = %q, want %q", renderErr.Code, CodeUnsupportedFormat)
	}
}

func TestRenderErrorString(t *testing.T) {
	tests := []struct {
		err  *RenderError
		want string
	}{
		{&RenderError{Code: CodeSyntax, Line: 2, Column: 6, Message: "invalid Mermaid syntax"}, "mermaid: syntax at 2:6: invalid Mermaid syntax"},
		{&RenderError{Code: CodeSyntax, Line: 2, Message: "invalid Mermaid syntax"}, "mermaid: syntax at line 2: invalid Mermaid syntax"},
		{&RenderError{Code: CodeInternal}, "mermaid: internal: render failed"},
	}
	for _, test := range tests {
		if got := test.err.Error(); got != test.want {
			t.Errorf("Error() = %q, want %q", got, test.want)
		}
	}
	var nilErr *RenderError
	if got := nilErr.Error(); got != "<nil>" {
		t.Errorf("nil Error() = %q, want <nil>", got)
	}
}

func TestMergeLimitsDefaults(t *testing.T) {
	got := mergeLimits(defaultLimits, Limits{
		MaxSourceBytes: -1,
		MaxEdges:       -1,
		MaxOutputBytes: -1,
		MaxPixels:      -1,
		Timeout:        -1,
	})
	if got != defaultLimits {
		t.Errorf("negative limits = %+v, want defaults %+v", got, defaultLimits)
	}

	got = mergeLimits(defaultLimits, Limits{MaxSourceBytes: 8, MaxEdges: 3})
	if got.MaxSourceBytes != 8 || got.MaxEdges != 3 {
		t.Errorf("overrides = %+v, want source 8 and edges 3", got)
	}
	if got.MaxOutputBytes != defaultMaxOutputBytes || got.Timeout != defaultTimeout {
		t.Errorf("unset fields = %+v, want defaults", got)
	}
}

func TestConcurrentRenders(t *testing.T) {
	const goroutines = 4
	var wg sync.WaitGroup
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := testEngine.Render(context.Background(), Request{
				Source: flowSource,
				Theme:  Theme{Dark: true},
			})
			if err != nil {
				errs <- err
				return
			}
			if result.Kind != "flowchart" || len(result.Data) == 0 {
				errs <- fmt.Errorf("unexpected result: kind=%q bytes=%d", result.Kind, len(result.Data))
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func TestRepeatedRenders(t *testing.T) {
	first := renderOK(t, Request{Source: flowSource, Theme: Theme{Dark: true}})
	for i := 0; i < 3; i++ {
		next := renderOK(t, Request{Source: flowSource, Theme: Theme{Dark: true}})
		if next.Kind != first.Kind {
			t.Errorf("render %d Kind = %q, want %q", i, next.Kind, first.Kind)
		}
		if next.Width != first.Width || next.Height != first.Height {
			t.Errorf("render %d dimensions = %vx%v, want %vx%v",
				i, next.Width, next.Height, first.Width, first.Height)
		}
	}
}

func TestOptions(t *testing.T) {
	eng, err := New(
		WithLimits(Limits{MaxSourceBytes: 8}),
		WithTimeout(50*time.Millisecond),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()

	concrete := eng.(*engine)
	if concrete.limits.MaxSourceBytes != 8 {
		t.Errorf("MaxSourceBytes = %d, want 8", concrete.limits.MaxSourceBytes)
	}
	if concrete.limits.Timeout != 50*time.Millisecond {
		t.Errorf("Timeout = %v, want 50ms", concrete.limits.Timeout)
	}
	if concrete.limits.MaxPixels != defaultMaxPixels {
		t.Errorf("MaxPixels = %d, want default %d", concrete.limits.MaxPixels, defaultMaxPixels)
	}

	_, err = eng.Render(context.Background(), Request{Source: flowSource})
	var renderErr *RenderError
	if !errors.As(err, &renderErr) || renderErr.Code != CodeTooLarge {
		t.Fatalf("error = %v, want too-large", err)
	}
}

func TestClose(t *testing.T) {
	engine, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if err := engine.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := engine.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	_, err = engine.Render(context.Background(), Request{Source: flowSource})
	if !errors.Is(err, ErrClosed) {
		t.Errorf("Render after Close error = %v, want ErrClosed", err)
	}
}

func TestDescribe(t *testing.T) {
	caps := testEngine.Describe()
	if caps.Name != "pele" {
		t.Errorf("Name = %q", caps.Name)
	}
	if caps.Version != "1.13.0" {
		t.Errorf("Version = %q", caps.Version)
	}
	if len(caps.Formats) != 1 || caps.Formats[0] != SVG {
		t.Errorf("Formats = %v, want [SVG]", caps.Formats)
	}
	if len(caps.Kinds) == 0 {
		t.Error("Kinds is empty")
	}
	caps.Kinds[0] = "mutated"
	if got := testEngine.Describe().Kinds[0]; got == "mutated" {
		t.Error("Describe returned a shared Kinds slice")
	}
	caps.Formats[0] = PNG
	if got := testEngine.Describe().Formats[0]; got != SVG {
		t.Error("Describe returned a shared Formats slice")
	}
}

func TestBundleDigest(t *testing.T) {
	sum := sha256.Sum256([]byte(peleBundle))
	const want = "dec4a70848b70495e489274dfcf879dd08f54960e40358466a042d90624e8ea3"
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("bundle SHA-256 = %s, want %s", got, want)
	}
}

func runtimeLive(eng Engine) bool {
	concrete, ok := eng.(*engine)
	if !ok {
		return false
	}
	concrete.mu.Lock()
	defer concrete.mu.Unlock()
	return concrete.rt != nil && concrete.render != nil
}

func renderOK(t *testing.T, req Request) Result {
	t.Helper()
	result, err := testEngine.Render(context.Background(), req)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if result.Format != SVG {
		t.Errorf("Format = %v, want SVG", result.Format)
	}
	if len(result.Data) == 0 {
		t.Fatal("empty SVG")
	}
	if result.Width <= 0 || result.Height <= 0 {
		t.Errorf("dimensions = %vx%v, want > 0", result.Width, result.Height)
	}
	if result.Kind == "" {
		t.Error("Kind is empty")
	}
	assertSafeSVG(t, result.Data)
	return result
}

func assertSafeSVG(t *testing.T, data []byte) {
	t.Helper()
	validateXML(t, data)
	assertNoExecutableMarkup(t, data)

	// Escaped label text may legitimately contain the words "script" or
	// "javascript:"; only raw element openers are rejected.
	lower := strings.ToLower(string(data))
	for _, marker := range []string{
		"<script", "<foreignobject", "<image", "<iframe", "<object", "<embed", "<style",
	} {
		if strings.Contains(lower, marker) {
			t.Errorf("SVG contains executable element %q", marker)
		}
	}
}

// assertNoExecutableMarkup walks the SVG and rejects executable or external
// attributes and elements. Character data is ignored: escaped label text is
// inert and is allowed to mention scripts, URLs or event names.
func assertNoExecutableMarkup(t *testing.T, data []byte) {
	t.Helper()
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("parse SVG: %v", err)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		name := strings.ToLower(start.Name.Local)
		switch name {
		case "script", "foreignobject", "image", "iframe", "object", "embed", "style":
			t.Errorf("SVG contains <%s> element", name)
		}
		for _, attr := range start.Attr {
			attrName := strings.ToLower(attr.Name.Local)
			attrValue := strings.ToLower(attr.Value)
			if attrName == "href" {
				t.Errorf("<%s> has href attribute", name)
			}
			if strings.HasPrefix(attrName, "on") {
				t.Errorf("<%s> has event handler attribute %q", name, attrName)
			}
			if attrName == "xmlns" {
				if attrValue == "http://www.w3.org/2000/svg" {
					continue
				}
				t.Errorf("<%s> has unexpected namespace %q", name, attrValue)
			}
			if strings.Contains(attrValue, "http://") || strings.Contains(attrValue, "https://") {
				t.Errorf("<%s> attribute %q has an external URL", name, attrName)
			}
			if strings.Contains(attrValue, "javascript:") ||
				strings.Contains(attrValue, "vbscript:") ||
				strings.Contains(attrValue, "data:") {
				t.Errorf("<%s> attribute %q has an executable URL", name, attrName)
			}
			if strings.Contains(attrValue, "url(") &&
				(strings.Contains(attrValue, "http") || strings.Contains(attrValue, "//")) {
				t.Errorf("<%s> attribute %q has an external url()", name, attrName)
			}
		}
	}
}

func validateXML(t *testing.T, data []byte) {
	t.Helper()
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		_, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatalf("SVG is not well-formed XML: %v", err)
		}
	}
}

func rootStyle(t *testing.T, data []byte) string {
	t.Helper()
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			t.Fatal("no svg root element")
		}
		if err != nil {
			t.Fatalf("parse SVG: %v", err)
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "svg" {
			continue
		}
		for _, attr := range start.Attr {
			if attr.Name.Local == "style" {
				return attr.Value
			}
		}
		t.Fatal("svg root has no style attribute")
	}
}

func largeFlowchart(nodes int) string {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	for i := 0; i < nodes; i++ {
		fmt.Fprintf(&b, "  N%d[Node %d] --> N%d[Node %d]\n", i, i, i+1, i+1)
	}
	return b.String()
}

func BenchmarkRender(b *testing.B) {
	req := Request{Source: flowSource, Theme: Theme{}}
	// Warm up the runtime and the text measurer cache.
	if _, err := testEngine.Render(context.Background(), req); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := testEngine.Render(context.Background(), req); err != nil {
			b.Fatal(err)
		}
	}
}
