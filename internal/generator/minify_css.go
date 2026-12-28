package generator

// What the CSS minifier may rewrite and what it must copy (#522).
//
// The whitespace rules used to run over the whole stylesheet, strings
// included, so `content: ": "` came out as `content:":"` and
// `[data-x="one  two"]` stopped matching its element. The build still passed:
// the result parses, it just means something else. Now a stylesheet is cut
// into code and verbatim spans first, and only code is rewritten.

import "strings"

// cssSpan is a stretch of a stylesheet: code the minifier may rewrite, or
// text it must copy byte for byte.
type cssSpan struct {
	text     string
	verbatim bool
}

// rewriteCSSCode applies rewrite to every code span of s and copies the
// verbatim spans unchanged. trimEnd (whitespace runes) is then cut from the
// end of the stylesheet when the end is code: an unterminated string there
// keeps its trailing spaces.
func rewriteCSSCode(s string, rewrite func(string) string, trimEnd func(rune) bool) string {
	spans := splitCSSVerbatim(s)
	var b strings.Builder
	b.Grow(len(s))
	for i, sp := range spans {
		text := sp.text
		if !sp.verbatim {
			text = rewrite(text)
			if i == len(spans)-1 {
				text = strings.TrimRightFunc(text, trimEnd)
			}
		}
		b.WriteString(text)
	}
	return b.String()
}

// splitCSSVerbatim cuts a comment-stripped stylesheet into code and verbatim
// spans. Verbatim are quoted strings, an unquoted url(...) and any comment
// still present: a kept licence notice, or an unterminated comment, whose
// rest is kept for the same reason stripComments keeps it.
func splitCSSVerbatim(s string) []cssSpan {
	var spans []cssSpan
	codeStart := 0
	for i := 0; i < len(s); {
		end := cssVerbatimEnd(s, i)
		if end == i {
			i++
			continue
		}
		if i > codeStart {
			spans = append(spans, cssSpan{text: s[codeStart:i]})
		}
		spans = append(spans, cssSpan{text: s[i:end], verbatim: true})
		i, codeStart = end, end
	}
	if codeStart < len(s) {
		spans = append(spans, cssSpan{text: s[codeStart:]})
	}
	return spans
}

// cssVerbatimEnd returns the end of the verbatim span that starts at i, or i
// when none starts there.
func cssVerbatimEnd(s string, i int) int {
	switch {
	case s[i] == '"' || s[i] == '\'':
		return scanQuoted(s, i)
	case strings.HasPrefix(s[i:], "/*"):
		if j := strings.Index(s[i+2:], "*/"); j >= 0 {
			return i + 2 + j + 2
		}
		return len(s)
	case isUnquotedURL(s, i):
		return scanURLBody(s, i+len("url("))
	}
	return i
}

// isUnquotedURL reports whether a url( token whose argument is not a quoted
// string starts at i. A quoted argument is an ordinary string and is kept as
// one; the parentheses around it are code.
func isUnquotedURL(s string, i int) bool {
	if len(s)-i < len("url(") || !strings.EqualFold(s[i:i+len("url(")], "url(") {
		return false
	}
	if i > 0 && isCSSNameByte(s[i-1]) {
		return false // myurl(, --url( — another function
	}
	rest := strings.TrimLeft(s[i+len("url("):], " \t\n\r\f")
	return rest == "" || (rest[0] != '"' && rest[0] != '\'')
}

// scanURLBody returns the index just past the `)` that closes an unquoted
// url(), honouring backslash escapes. Without one, the rest of the stylesheet
// is the argument: copying it is safe, rewriting it is not.
func scanURLBody(s string, i int) int {
	for ; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case ')':
			return i + 1
		}
	}
	return len(s)
}

// isCSSNameByte reports whether c can be part of a CSS identifier.
func isCSSNameByte(c byte) bool {
	return c == '-' || c == '_' || c >= 0x80 ||
		(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}
