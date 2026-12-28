package generator

// The CSS minifier must not change what a quoted string or an unquoted url()
// says (#522). Whitespace inside them is content: `content: ": "` renders the
// space, `[data-x="one  two"]` matches only that exact value.

import "testing"

func TestMinifyCSSKeepsStringsByteForByte(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{
			name: "runs of spaces inside strings (issue example)",
			in: `.a::before { content: "a  b   c"; }
[data-x="one  two"] { color: red; }
.grid { grid-template-areas: "head  head" "side  main"; }
`,
			want: `.a::before{content:"a  b   c";}[data-x="one  two"]{color:red;}.grid{grid-template-areas:"head  head" "side  main";}`,
		},
		{
			name: "spaces next to punctuation inside strings (issue comment)",
			in: `.a::after { content: ": "; }
.b::after { content: "a: b"; }
.c::after { content: " ; "; }
.d::after { content: "x , y { z }"; }
`,
			want: `.a::after{content:": ";}.b::after{content:"a: b";}.c::after{content:" ; ";}.d::after{content:"x , y { z }";}`,
		},
		{
			name: "single quotes and escaped quotes",
			in:   `.e::after { content: 'it\'s  ok'; } .f::after { content: "say \"a  b\""; }`,
			want: `.e::after{content:'it\'s  ok';}.f::after{content:"say \"a  b\"";}`,
		},
		{
			name: "an escaped newline continues the string",
			in:   ".g::after { content: \"a \\\n  b\"; }",
			want: ".g::after{content:\"a \\\n  b\";}",
		},
		{
			name: "unquoted url() contents are kept",
			in:   ".h { background: url( img/a , b.png ); } .i { background: URL(x;y: z.png); }",
			want: ".h{background:url( img/a , b.png );}.i{background:URL(x;y: z.png);}",
		},
		{
			name: "quoted url() keeps the string and squeezes around it",
			in:   `.j { background: url( "a  b.png" ) ; }`,
			want: `.j{background:url( "a  b.png" );}`,
		},
		{
			name: "a function whose name ends in url is ordinary code",
			in:   `.k { --v: myurl(a , b); }`,
			want: `.k{--v:myurl(a,b);}`,
		},
		{
			name: "an unterminated url() keeps the rest of the file",
			in:   `.l { background: url(a , b`,
			want: `.l{background:url(a , b`,
		},
		{
			name: "an escaped parenthesis does not close url()",
			in:   `.m { background: url(a\)  b.png) ; }`,
			want: `.m{background:url(a\)  b.png);}`,
		},
		{
			name: "an unterminated string at the end is not trimmed",
			in:   `  .n { content: "x  `,
			want: `.n{content:"x  `,
		},
		{
			name: "a file that starts with a string",
			in:   `"a  b"  ; .o { color: red }  `,
			want: `"a  b";.o{color:red}`,
		},
	}
	for _, c := range cases {
		if got := minifyCSS(c.in, true); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

// TestMinifyCSSLinePreservingKeepsStrings: the source-map mode collapses runs
// of spaces in code only, and still keeps one output line per input line.
func TestMinifyCSSLinePreservingKeepsStrings(t *testing.T) {
	in := ".a  {  content: \"a   b\";  }  \n.b { background: url(x   y.png) }   \n  .c   {}  "
	want := ".a { content: \"a   b\"; }\n.b { background: url(x   y.png) }\n .c {}"
	if got := minifyCSSLinePreserving(in, true); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestSplitCSSVerbatim pins where the verbatim spans start and end.
func TestSplitCSSVerbatim(t *testing.T) {
	got := splitCSSVerbatim(`a{b:"c d"}e{f:url(g h)}/*! i */`)
	want := []cssSpan{
		{text: "a{b:"},
		{text: `"c d"`, verbatim: true},
		{text: "}e{f:"},
		{text: "url(g h)", verbatim: true},
		{text: "}"},
		{text: "/*! i */", verbatim: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d spans %+v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("span %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	// An unterminated comment keeps the rest of the stylesheet, as
	// stripComments does.
	if got := minifyCSS("a { b: c; }\n/* open  {  x }", true); got != "a{b:c;}/* open  {  x }" {
		t.Errorf("unterminated comment: got %q", got)
	}
	if spans := splitCSSVerbatim(""); len(spans) != 0 {
		t.Errorf("empty input gave %+v", spans)
	}
}
