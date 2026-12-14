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
	},
	{
		name: "sequence",
		source: `sequenceDiagram
  Alice->>John: Hello John, how are you?
  John-->>Alice: Great!`,
		wantKind: "sequence",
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
	},
	{
		name: "er",
		source: `erDiagram
  CUSTOMER ||--o{ ORDER : places
  ORDER ||--|{ LINE-ITEM : contains
  CUSTOMER }|..|{ DELIVERY-ADDRESS : uses`,
		wantKind: "er",
	},
	{
		name: "pie",
		source: `pie title Pets adopted by volunteers
  "Dogs" : 386
  "Cats" : 85
  "Rats" : 15`,
		wantKind: "pie",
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
	},
	{
		name: "gitGraph",
		source: `gitGraph
  commit
  branch develop
  checkout develop
  commit
  checkout main
  merge develop`,
		wantKind: "gitGraph",
	},
	{
		name: "timeline",
		source: `timeline
  title History of social media
  2002 : LinkedIn
  2004 : Facebook
  2006 : Twitter`,
		wantKind: "timeline",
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
	},
	{
		name: "CJK flowchart",
		source: `flowchart LR
  用户[用户] -->|提交| 网关[API 网关]
  网关 --> 数据库[(数据库)]`,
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
	result := renderOK(t, Request{Source: diagramFixtures[len(diagramFixtures)-1].source})
	if result.Width <= 0 || result.Height <= 0 {
		t.Fatalf("dimensions = %vx%v", result.Width, result.Height)
	}
	// Pele's default measurement must handle CJK without a font dependency.
	if result.Width < 100 {
		t.Errorf("CJK flowchart width = %v, unexpectedly narrow", result.Width)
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
// runtime instead of reusing the interrupted one.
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

	result := renderOK(t, Request{Source: flowSource})
	if result.Kind != "flowchart" {
		t.Errorf("recovery render Kind = %q, want flowchart", result.Kind)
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
}

func TestBundleDigest(t *testing.T) {
	sum := sha256.Sum256([]byte(peleBundle))
	const want = "dec4a70848b70495e489274dfcf879dd08f54960e40358466a042d90624e8ea3"
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("bundle SHA-256 = %s, want %s", got, want)
	}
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

	lower := strings.ToLower(string(data))
	if rest := strings.ReplaceAll(lower, "http://www.w3.org/2000/svg", ""); strings.Contains(rest, "http://") || strings.Contains(rest, "https://") {
		t.Error("SVG contains an external http(s) reference")
	}
	for _, forbidden := range []string{
		"<foreignobject",
		"<script",
		"<image",
		"javascript:",
		"xlink:",
		" href=",
		"url(http",
		"url(https",
		"@import",
	} {
		if strings.Contains(lower, forbidden) {
			t.Errorf("SVG contains forbidden %q", forbidden)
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
