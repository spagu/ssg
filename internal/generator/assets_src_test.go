package generator

import (
	"strings"
	"testing"
)

// The defaults must stay byte-identical to what 1.9.20 wrote (#496).
func TestAssetsSrc_DefaultsByteIdentical(t *testing.T) {
	gotM := injectMermaidAssets("<body>x</body>", "neutral", "", "")
	wantM := `<body>x<script type="module">import mermaid from "https://cdn.jsdelivr.net/npm/mermaid@` + mermaidVersion +
		`/dist/mermaid.esm.min.mjs";mermaid.initialize({startOnLoad:true,theme:"neutral"});</script>` + "\n</body>"
	if gotM != wantM {
		t.Fatalf("mermaid default changed:\n%s\n%s", gotM, wantM)
	}
	base := "https://cdn.jsdelivr.net/npm/katex@" + katexVersion + "/dist/"
	gotK := injectKatexAssets("<head></head><body></body>", "")
	wantK := `<head><link rel="stylesheet" href="` + base + `katex.min.css" crossorigin="anonymous">` + "\n</head><body>" +
		`<script defer src="` + base + `katex.min.js" crossorigin="anonymous"></script>` +
		`<script defer src="` + base + `contrib/auto-render.min.js" crossorigin="anonymous"></script>` +
		`<script>document.addEventListener("DOMContentLoaded",function(){renderMathInElement(document.body,` +
		`{delimiters:[{left:"$$",right:"$$",display:true},{left:"\\(",right:"\\)",display:false}]});});</script>` + "\n</body>"
	if gotK != wantK {
		t.Fatalf("katex default changed:\n%s\n%s", gotK, wantK)
	}
}

func TestAssetsSrc_MermaidCustom(t *testing.T) {
	out := injectMermaidAssets("<body></body>", "", "", "/js/mermaid/mermaid.esm.min.mjs")
	if !strings.Contains(out, `import mermaid from "/js/mermaid/mermaid.esm.min.mjs";`) || strings.Contains(out, "jsdelivr") {
		t.Fatalf("custom src not used:\n%s", out)
	}
	// Defence in depth: a hostile value cannot close the script.
	out = injectMermaidAssets("<body></body>", "", "", `/x"</script><b>`)
	if strings.Contains(out, "</script><b>") {
		t.Fatalf("src not escaped:\n%s", out)
	}
}

func TestAssetsSrc_KatexCustom(t *testing.T) {
	for _, src := range []string{"/js/katex", "/js/katex/"} {
		out := injectKatexAssets("<head></head><body></body>", src)
		for _, want := range []string{`href="/js/katex/katex.min.css"`, `src="/js/katex/katex.min.js"`, `src="/js/katex/contrib/auto-render.min.js"`} {
			if !strings.Contains(out, want) {
				t.Errorf("src %q: missing %s in\n%s", src, want, out)
			}
		}
		if strings.Contains(out, "jsdelivr") {
			t.Errorf("CDN leaked for %q", src)
		}
	}
	out := injectKatexAssets("<head></head><body></body>", `/a"><script>`)
	if strings.Contains(out, `"><script>`) {
		t.Fatalf("src not escaped:\n%s", out)
	}
}

func TestAssetsSrc_MermaidNotInjectedTwice(t *testing.T) {
	g := &Generator{config: Config{MermaidSrc: "/js/m/mermaid.esm.min.mjs"}}
	once := g.mermaidHTMLString(`<body><pre class="mermaid">a</pre></body>`)
	if twice := g.mermaidHTMLString(once); twice != once {
		t.Fatalf("second pass changed the page:\n%s", twice)
	}
}
