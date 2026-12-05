package deploy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestCreateDeploymentSendsControlFilesAsFileParts parses the deployment request
// and checks every control file arrives as a file part named after itself (#492).
func TestCreateDeploymentSendsControlFilesAsFileParts(t *testing.T) {
	want := map[string]string{
		"_headers":     "/*\n  X-Frame-Options: DENY\n",
		"_redirects":   "/old /new 301\n",
		"_routes.json": `{"version":1}`,
		"_worker.js":   "export default {}",
	}
	type part struct{ fileName, content string }
	got := map[string]part{}
	fields := map[string]string{}
	var order []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Errorf("content type: %v", err)
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		for {
			p, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("next part: %v", err)
			}
			data, _ := io.ReadAll(p)
			if p.FileName() == "" {
				fields[p.FormName()] = string(data)
				continue
			}
			order = append(order, p.FormName())
			got[p.FormName()] = part{p.FileName(), string(data)}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": map[string]string{"url": "https://example.com"}})
	}))
	t.Cleanup(srv.Close)

	c := NewCloudflarePages(CloudflareConfig{AccountID: "a", APIToken: "t", Project: "p", Branch: "main", Quiet: true})
	c.baseURL = srv.URL
	files := &siteFiles{special: want, assets: []asset{{Path: "/index.html", Hash: "h1"}}}
	if _, err := c.createDeployment(context.Background(), files); err != nil {
		t.Fatalf("createDeployment: %v", err)
	}
	for name, content := range want {
		p, ok := got[name]
		if !ok {
			t.Errorf("%s: not sent as a file part (fields: %v)", name, fields)
			continue
		}
		if p.fileName != name || p.content != content {
			t.Errorf("%s: filename %q content %q", name, p.fileName, p.content)
		}
	}
	if strings.Join(order, ",") != "_headers,_redirects,_routes.json,_worker.js" {
		t.Errorf("part order = %v", order)
	}
	if fields["branch"] != "main" || !strings.Contains(fields["manifest"], `"/index.html":"h1"`) {
		t.Errorf("plain fields = %v", fields)
	}
}

func TestWriteFilePartError(t *testing.T) {
	mw := multipart.NewWriter(failWriter{})
	if err := writeFilePart(mw, "_headers", "x"); err == nil {
		t.Error("expected write error")
	}
}

// TestWriteDeploymentFormWriteErrors fails the writer after every possible byte
// count, so each step of the form (manifest, branch, file parts, close) reports
// its write error.
func TestWriteDeploymentFormWriteErrors(t *testing.T) {
	c := NewCloudflarePages(CloudflareConfig{Branch: "main"})
	files := &siteFiles{special: map[string]string{"_headers": strings.Repeat("h", 64), "_redirects": "/a /b 301"}}
	var full bytes.Buffer
	if _, err := c.writeDeploymentForm(&full, files); err != nil {
		t.Fatal(err)
	}
	for n := 0; n < full.Len(); n++ {
		if _, err := c.writeDeploymentForm(&failAfter{left: n}, files); err == nil {
			t.Fatalf("budget %d of %d: expected a write error", n, full.Len())
		}
	}
}

// failAfter accepts left bytes, then fails every write.
type failAfter struct{ left int }

func (f *failAfter) Write(p []byte) (int, error) {
	if len(p) > f.left {
		n := f.left
		f.left = 0
		return n, errors.New("short write")
	}
	f.left -= len(p)
	return len(p), nil
}

type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("boom") }

// TestFirstHeaderProbe checks which _headers rule the post-deploy check probes.
func TestFirstHeaderProbe(t *testing.T) {
	cases := []struct {
		name, in string
		want     headerProbe
		ok       bool
	}{
		{"root wildcard", "/*\n  X-Frame-Options: DENY\n", headerProbe{"/", "X-Frame-Options"}, true},
		{"literal path, CRLF", "/robots.txt\r\n  X-Robots-Tag: noindex\r\n", headerProbe{"/robots.txt", "X-Robots-Tag"}, true},
		{"skips non-concrete", "# c\n\n/css/*\n  Cache-Control: x\n/:id\n  A: b\nhttps://example.com/*\n  B: c\n/a\n\t! Cache-Control\n\tX-Test: 1\n", headerProbe{"/a", "X-Test"}, true},
		{"orphan header and empty name", "  X: y\n/b\n  : nothing\n  novalue\n", headerProbe{}, false},
		{"empty", "", headerProbe{}, false},
	}
	for _, tc := range cases {
		got, ok := firstHeaderProbe(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s: got %+v %v, want %+v %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// probeSite serves the deployment: header set from the attempt number onward
// (0 = never), counting requests.
func probeSite(t *testing.T, header string, fromAttempt int32, hits *int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(hits, 1)
		if fromAttempt > 0 && n >= fromAttempt {
			w.Header().Set(header, "set")
		}
		_, _ = io.WriteString(w, "ok")
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newProbeDeployer(quiet bool) (*CloudflarePages, *bytes.Buffer) {
	c := NewCloudflarePages(CloudflareConfig{Quiet: quiet})
	c.probeDelay = time.Millisecond
	var warn bytes.Buffer
	c.warnOut = &warn
	return c, &warn
}

func TestVerifyHeadersAppliedAfterRetry(t *testing.T) {
	var hits int32
	srv := probeSite(t, "X-Frame-Options", 3, &hits)
	c, warn := newProbeDeployer(false)
	out := captureStdout(t, func() {
		c.verifyHeaders(context.Background(), srv.URL+"/", "/*\n  X-Frame-Options: DENY\n")
	})
	if hits != 3 || warn.Len() != 0 || !strings.Contains(out, "_headers applied (X-Frame-Options on /)") {
		t.Errorf("hits=%d warn=%q out=%q", hits, warn.String(), out)
	}
}

func TestVerifyHeadersMissingWarnsEvenWhenQuiet(t *testing.T) {
	var hits int32
	srv := probeSite(t, "X-Robots-Tag", 0, &hits)
	c, warn := newProbeDeployer(true)
	out := captureStdout(t, func() {
		c.verifyHeaders(context.Background(), srv.URL, "/robots.txt\n  X-Robots-Tag: noindex\n")
	})
	if hits != headerProbeAttempts || out != "" {
		t.Errorf("hits=%d out=%q", hits, out)
	}
	for _, want := range []string{"X-Robots-Tag is missing on " + srv.URL + "/robots.txt", "curl -I", "docs/DEPLOYMENT.md"} {
		if !strings.Contains(warn.String(), want) {
			t.Errorf("warning %q lacks %q", warn.String(), want)
		}
	}
}

func TestVerifyHeadersUnreachableIsNotAWarning(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close() // connection refused
	c, warn := newProbeDeployer(false)
	out := captureStdout(t, func() {
		c.verifyHeaders(context.Background(), srv.URL, "/*\n  X: y\n")
	})
	if warn.Len() != 0 || !strings.Contains(out, "Could not check _headers") {
		t.Errorf("warn=%q out=%q", warn.String(), out)
	}
}

func TestVerifyHeadersSkips(t *testing.T) {
	c, warn := newProbeDeployer(false)
	c.probe = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Error("no request expected")
		return nil, errors.New("unexpected")
	})}
	out := captureStdout(t, func() {
		c.verifyHeaders(context.Background(), "https://example.com", "/css/*\n  Cache-Control: x\n")
		c.verifyHeaders(context.Background(), "", "/*\n  X: y\n")
	})
	if out != "" || warn.Len() != 0 {
		t.Errorf("out=%q warn=%q", out, warn.String())
	}
}

func TestVerifyHeadersSchemeLessURLAndBadRequest(t *testing.T) {
	var seen string
	c, warn := newProbeDeployer(true)
	c.probeAttempts = 1
	c.probe = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		seen = r.URL.String()
		return &http.Response{StatusCode: 200, Header: http.Header{"X": {"y"}}, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	c.verifyHeaders(context.Background(), "dep.example.com", "/*\n  X: y\n")
	if seen != "https://dep.example.com/" || warn.Len() != 0 {
		t.Errorf("seen=%q warn=%q", seen, warn.String())
	}
	if _, err := c.hasHeader(context.Background(), "http://bad host", "X"); err == nil {
		t.Error("expected request build error")
	}
}

func TestVerifyHeadersCancelledDuringWait(t *testing.T) {
	var hits int32
	srv := probeSite(t, "X", 0, &hits)
	c, warn := newProbeDeployer(false)
	c.probeDelay = time.Hour
	ctx, cancel := context.WithCancel(context.Background())
	c.probe = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		defer cancel() // cancel after the first (missing) answer
		return http.DefaultTransport.RoundTrip(r)
	})}
	c.verifyHeaders(ctx, srv.URL, "/*\n  X: y\n")
	if hits != 1 || warn.Len() != 0 {
		t.Errorf("hits=%d warn=%q", hits, warn.String())
	}
}

// TestDeployWarnsWhenHeadersNotApplied runs the whole Direct Upload against a
// mock whose deployment never sends the header (#492): the deploy still succeeds.
func TestDeployWarnsWhenHeadersNotApplied(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ok := func(result any) {
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "result": result})
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/upload-token"):
			ok(map[string]string{"jwt": "j"})
		case strings.HasSuffix(r.URL.Path, "/check-missing"):
			ok([]string{})
		case strings.HasSuffix(r.URL.Path, "/upload"):
			ok(true)
		case strings.HasSuffix(r.URL.Path, "/deployments"):
			ok(map[string]string{"url": srv.URL})
		}
	}))
	t.Cleanup(srv.Close)
	c, warn := newProbeDeployer(true)
	c.cfg = CloudflareConfig{AccountID: "a", APIToken: "t", Project: "p", Quiet: true}
	c.baseURL = srv.URL
	if _, err := c.Deploy(context.Background(), writeSite(t)); err != nil {
		t.Fatalf("Deploy: %v", err)
	}
	if !strings.Contains(warn.String(), "X-Frame-Options is missing") {
		t.Errorf("warning = %q", warn.String())
	}

	// No _headers in the output: no check, no warning.
	warn.Reset()
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "index.html"), []byte("x"), 0o644)
	if _, err := c.Deploy(context.Background(), dir); err != nil || warn.Len() != 0 {
		t.Errorf("err=%v warn=%q", err, warn.String())
	}
}

// TestDeployCloudflareWranglerDefaultRunner takes the default runner with a
// cancelled context, so nothing is started (exec refuses a done context).
func TestDeployCloudflareWranglerDefaultRunner(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := deployCloudflareWrangler(ctx, Options{Dir: t.TempDir(), Project: "p", Quiet: true}); err == nil {
		t.Error("expected an error from the cancelled runner")
	}
}

// TestCloudflareDoBodyReadError cuts the API response short of its length.
func TestCloudflareDoBodyReadError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = io.WriteString(w, "{")
	}))
	t.Cleanup(srv.Close)
	c := NewCloudflarePages(CloudflareConfig{})
	if _, err := c.do(context.Background(), http.MethodGet, srv.URL, "t", "", nil); err == nil {
		t.Error("expected a body read error")
	}
}

func TestSleepCtx(t *testing.T) {
	if !sleepCtx(context.Background(), time.Millisecond) {
		t.Error("expected the wait to finish")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// captureStdout returns what fn prints to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()
	fn()
	_ = w.Close()
	data, _ := io.ReadAll(r)
	return string(data)
}
