package deploy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Defaults for the post-deploy _headers check (#492). A new deployment can take
// a few seconds to answer with its rules, so the probe retries briefly; the whole
// check is best effort and never fails the deploy.
const (
	headerProbeAttempts = 4
	headerProbeDelay    = 5 * time.Second
	headerProbeTimeout  = 10 * time.Second
)

// headersDocsHint points the warning at the section that explains the check.
const headersDocsHint = "docs/DEPLOYMENT.md, \"Checking which control files were applied\""

// headerProbe is one concrete request the check can make: a path from a _headers
// rule and one header that rule sets.
type headerProbe struct {
	Path   string
	Header string
}

// firstHeaderProbe picks the first _headers rule whose pattern names a concrete
// path — `/*` (probed as `/`) or a literal path without `*` or `:placeholder` —
// and the first header it sets. Rules for absolute URLs, `! Name` removals and
// comments are skipped. ok is false when no rule qualifies (#492).
func firstHeaderProbe(headers string) (headerProbe, bool) {
	path := ""
	for _, raw := range strings.Split(headers, "\n") {
		line := strings.TrimRight(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if line[0] != ' ' && line[0] != '\t' {
			path = probePath(trimmed)
			continue
		}
		if path == "" || strings.HasPrefix(trimmed, "!") {
			continue
		}
		if name, _, found := strings.Cut(trimmed, ":"); found && strings.TrimSpace(name) != "" {
			return headerProbe{Path: path, Header: strings.TrimSpace(name)}, true
		}
	}
	return headerProbe{}, false
}

// probePath maps a _headers URL pattern to a path the check can request, or ""
// when the pattern does not name one concrete path.
func probePath(pattern string) string {
	if pattern == "/*" {
		return "/"
	}
	if !strings.HasPrefix(pattern, "/") || strings.ContainsAny(pattern, "*:") {
		return ""
	}
	return pattern
}

// verifyHeaders requests the deployment URL and warns when the header chosen by
// firstHeaderProbe is missing, i.e. the deployment did not apply _headers (#492).
// It stays silent when there is nothing to check; the success line honours
// Quiet, the warning does not. It never returns an error: the deploy itself
// already succeeded.
func (c *CloudflarePages) verifyHeaders(ctx context.Context, deployURL, headers string) {
	probe, ok := firstHeaderProbe(headers)
	if !ok || deployURL == "" {
		return
	}
	target := strings.TrimRight(deployURL, "/") + probe.Path
	if !strings.Contains(target, "://") {
		target = "https://" + target
	}
	var lastErr error
	for attempt := 0; attempt < c.probeAttempts; attempt++ {
		if attempt > 0 && !sleepCtx(ctx, c.probeDelay) {
			return // cancelled: no verdict, no warning
		}
		var present bool
		present, lastErr = c.hasHeader(ctx, target, probe.Header)
		if present {
			c.logf("✅ _headers applied (%s on %s)", probe.Header, probe.Path)
			return
		}
	}
	if lastErr != nil {
		c.logf("⚠️  Could not check _headers on %s: %v", target, lastErr)
		return
	}
	_, _ = fmt.Fprintf(c.warnOut,
		"⚠️  _headers was uploaded but not applied: %s is missing on %s (rule %q). "+
			"Check the deployment with curl -I and see %s.\n",
		probe.Header, target, probe.Path, headersDocsHint)
}

// hasHeader makes one GET request and reports whether the response carries name.
func (c *CloudflarePages) hasHeader(ctx context.Context, target, name string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return false, err
	}
	resp, err := c.probe.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
	return resp.Header.Get(name) != "", nil
}

// sleepCtx waits d, returning false when ctx ends first.
func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
