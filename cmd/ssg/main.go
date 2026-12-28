// Package main provides the entry point for the SSG (Static Site Generator) CLI tool.
// Usage: ssg <source> <template> <domain> [options]
// Example: ssg krowy.net.2026-01-13110345 simple krowy.net --zip --webp
// Example: ssg my-content my-template example.com --http --watch
// Example: ssg --config .ssg.yaml
package main

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net"
	neturl "net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // embed the IANA zone db so --timezone works in static/Windows builds (I18N-001)

	"github.com/spagu/ssg/internal/admintheme"
	"github.com/spagu/ssg/internal/ai"
	"github.com/spagu/ssg/internal/config"
	"github.com/spagu/ssg/internal/deploy"
	"github.com/spagu/ssg/internal/engine"
	"github.com/spagu/ssg/internal/fetch"
	"github.com/spagu/ssg/internal/generator"
	"github.com/spagu/ssg/internal/mddb"
	"github.com/spagu/ssg/internal/modules"
	"github.com/spagu/ssg/internal/notify"
	"github.com/spagu/ssg/internal/theme"
	"github.com/spagu/ssg/internal/webp"
)

// Version is set by build flags; see version.go for a `go install` build.
var Version = devVersion

func main() {
	if code, done := run(os.Args[1:]); done {
		os.Exit(code)
	}
}

// run is main without the exit, so the whole startup sequence can be tested.
//
// It returns (code, true) when the program is finished and should exit with
// that code, and (0, false) when it has handed control to a loop that owns the
// process from here — the watcher, or the HTTP server. Splitting it this way
// keeps every decision main used to make in one testable place, and leaves
// main with the single thing a test cannot do: exit.
func run(args []string) (int, bool) {
	// Subcommands. Verb+noun pairs (new worker, import redirects) dispatch only
	// on a known noun so a source directory literally named "new"/"import" still
	// builds normally (GO-067). `init` is a standalone verb like `git init`.
	if code, handled := dispatchSingleVerb(args); handled {
		return code, true
	}
	if code, handled := dispatchSubcommand(args); handled {
		return code, true
	}

	cfg := loadConfig(args)
	parseFlags(args, cfg)
	validateRequiredFields(args, cfg)
	applyMinifyAll(cfg)
	setupTemplateEngine(cfg)
	// After validateRequiredFields, so --domain also beats the positional
	// <domain>; before the generator config, which every URL is built from.
	if err := resolveDomain(cfg, args); err != nil {
		errf("❌ Error: %v\n", err)
		return 1, true
	}
	downloadOnlineTheme(cfg)

	genCfg := createGeneratorConfig(cfg)

	// Which binary produced this output, on the first line of it (#193). A build
	// log read a month later — in CI, or on someone else's machine — otherwise
	// gives no way to tell whether the tool changed or the site did.
	logRunningVersion(cfg)

	// The ceiling goes on before any work, and after the version line, which
	// stays the first line of the log (#384).
	if !applyResources(resourceRequest(cfg), cfg.Quiet, func(f string, a ...any) { fmt.Printf(f, a...) }) {
		return 2, true
	}

	// A watch loop is where narrowing pays for itself: the alternative is a
	// full build on every save. One-shot builds stay full unless asked,
	// because a build nobody is waiting on should be the simple one (GO-094).
	if cfg.Watch {
		cfg.Incremental = true
		genCfg.Incremental = true
	}

	// Edit mode is checked before the first build, so a refused combination
	// says so instead of building a site with an editor marker nobody serves.
	if !startEditMode(genCfg, cfg) {
		return 2, true
	}

	if !runInitialBuild(genCfg, cfg) && !cfg.Watch && !cfg.HTTP {
		return 1, true
	}

	if cfg.HTTP {
		if autoReloadEnabled(cfg) {
			setReloadHub(newLiveReloadHub())
		}
		startServerAsync(cfg)
	}

	if !ownsTheProcess(cfg) {
		return 0, true // a one-shot build: nothing is waiting on anything
	}
	runWatchOrServe(genCfg, cfg)
	return 0, false
}

// ownsTheProcess reports whether this run ends by handing control to something
// that keeps running — a watcher, or the HTTP server — rather than returning.
func ownsTheProcess(cfg *config.Config) bool {
	return cfg.Watch || cfg.HTTP || (cfg.Mddb.Watch && cfg.Mddb.Enabled)
}

// autoReloadEnabled reports whether live reload should run: it needs both the
// server and the watcher, and is on by default unless explicitly disabled.
func autoReloadEnabled(cfg *config.Config) bool {
	return cfg.HTTP && cfg.Watch && (cfg.AutoReload == nil || *cfg.AutoReload)
}

// applyMinifyAll sets all minify flags if minify_all is enabled. config.Load
// performs the same expansion for file-based configs, but this call is NOT
// redundant: it is the only expansion point when --minify-all is given on the
// command line (parsed after config load) or when no config file exists (GO-046).
func applyMinifyAll(cfg *config.Config) {
	if cfg.MinifyAll {
		cfg.MinifyHTML = true
		cfg.MinifyCSS = true
		cfg.MinifyJS = true
	}
}

// runInitialBuild performs the initial site build, returns true on success
func runInitialBuild(genCfg generator.Config, cfg *config.Config) bool {
	if err := build(genCfg, cfg); err != nil {
		if !cfg.Quiet {
			errf("❌ Error: %v\n", err)
		}
		return false
	}
	if !cfg.Quiet {
		fmt.Printf("✅ Site generated successfully to %s/\n", cfg.OutputDir)
	}
	return true
}

// runWatchOrServe handles watch mode loop or HTTP server blocking
func runWatchOrServe(genCfg generator.Config, cfg *config.Config) {
	if cfg.Mddb.Watch && cfg.Mddb.Enabled {
		runMddbWatchLoop(genCfg, cfg, nil) // the process's own loop: it ends with the process
	} else if cfg.Watch {
		runWatchLoop(genCfg, cfg, nil) // the process's own loop: it ends with the process
	} else if cfg.HTTP {
		select {}
	}
}

// runWatchLoop continuously watches for file changes and rebuilds. Rebuilds are
// gated on a content signature so that touch-only events (mtime bumped, bytes
// unchanged) do not trigger redundant work — a conservative first increment of
// incremental builds where any real change still triggers a full, correct rebuild
// (PLAT-006).
func runWatchLoop(genCfg generator.Config, cfg *config.Config, stop <-chan struct{}) {
	configPath := configPathOf(os.Args[1:])
	if !cfg.Quiet {
		fmt.Printf("👀 Watching for changes in %s...\n", strings.Join(watchedInputs(cfg, configPath), ", "))
	}
	// A configured worker defaults the watch runner to `wrangler pages dev`, so
	// the static preview and the Functions run together (GO-065). Only here, in
	// the watch path — a one-shot build must never start a runner. Generate a
	// starter wrangler.toml first when one is missing, so `wrangler pages dev`
	// has bindings to read (GO-077).
	ensureWranglerForWorkers(cfg)
	config.ApplyWorkerWatchDefaults(cfg)
	if cfg.WatchRunner != "" && !config.RunnerDisabled(cfg.WatchRunner) {
		cmd := startWatchRunner(watchRunnerSpec{
			Runner: cfg.WatchRunner,
			Config: cfg.WatchRunnerConfig,
			Dir:    cfg.WatchRunnerDir,
			Quiet:  cfg.Quiet,
		})
		if cmd != nil {
			defer func() {
				if cmd.Process != nil {
					_ = cmd.Process.Kill()
				}
			}()
		}
	}
	dirs := watchDirs(cfg)
	// One cache for the whole loop: unchanged files keep their hash between
	// polls, so a change event never re-reads the entire content tree (PERF-008).
	sigCache := newFileSigCache()
	lastBuild := time.Now()
	lastSig := sigCache.signature(dirs)
	configSig := configSignature(configPath)

	for {
		select {
		case <-stop:
			// The owner is done with this watcher. A nil channel never fires,
			// which is the main command's case: its watch loop ends with the
			// process. `ssg migrate --watch` does have an owner, and a watcher
			// outliving it kept rebuilding into whatever directory the process
			// had wandered to by then (#191).
			return
		case <-time.After(1 * time.Second):
		}
		// The config file is watched as an input of its own: an edit reloads it
		// and rebuilds with the new settings, so the watcher never keeps building
		// from the configuration it started with (#70).
		if sig := configSignature(configPath); sig != configSig {
			configSig = sig
			if newGen, newCfg, ok := reloadWatchConfig(os.Args[1:], configPath, cfg); ok {
				genCfg, cfg = newGen, newCfg
				dirs = watchDirs(cfg)
				sigCache = newFileSigCache()
				lastSig = sigCache.signature(dirs)
			}
			rebuildOnChange(genCfg, cfg)
			lastBuild = time.Now()
			continue
		}
		lastBuild, lastSig = watchIteration(dirs, sigCache, lastBuild, lastSig, func() {
			rebuildOnChange(genCfg, cfg)
		})
	}
}

// watchedInputs names what the watcher observes, so the startup line tells the
// truth about which edits trigger a rebuild (#70).
func watchedInputs(cfg *config.Config, configPath string) []string {
	inputs := []string{"content", "templates"}
	if cfg.DataDir != "" {
		inputs = append(inputs, "data")
	}
	if configPath != "" {
		inputs = append(inputs, "config ("+configPath+")")
	}
	return inputs
}

// reloadWatchConfig re-runs the startup configuration pipeline after the config
// file changed, returning the refreshed pair. On a config that no longer loads it
// reports the error and returns ok=false, so the watcher keeps the last good
// settings instead of dying on a half-saved edit.
//
// args are the command-line arguments the flags are re-applied from. They are a
// parameter rather than os.Args[1:] because `ssg mcp --watch` reloads through
// here too (#184), and its argument list still carries the `mcp` verb and the
// mcp-only flags — replaying those through parseFlags would read the subcommand
// name as a source directory.
func reloadWatchConfig(args []string, configPath string, old *config.Config) (generator.Config, *config.Config, bool) {
	cfg, err := loadConfigFile(configPath)
	if err != nil {
		if !old.Quiet {
			errf("❌ Config error: %v\n", err)
			fmt.Println("⚠️  Keeping the previous configuration — fix the file and save to retry...")
		}
		return generator.Config{}, nil, false
	}
	parseFlags(args, cfg) // command-line flags still win over the file
	if err := resolveDomain(cfg, args); err != nil {
		if !old.Quiet {
			errf("❌ Config error: %v\n", err)
			fmt.Println("⚠️  Keeping the previous configuration — fix the file and save to retry...")
		}
		return generator.Config{}, nil, false
	}
	applyMinifyAll(cfg)
	setupTemplateEngine(cfg)
	// Endpoints are served by the running server, which was wired at startup;
	// republish them or a route added to the config answers 404 until the
	// process restarts (#180).
	republishEndpoints(cfg)
	if !cfg.Quiet {
		fmt.Printf("♻️  Configuration reloaded from %s\n", configPath)
	}
	return createGeneratorConfig(cfg), cfg, true
}

// watchIteration runs one poll of the watch loop: detect changes, skip
// touch-only events, rebuild. It returns the updated lastBuild/lastSig pair.
// The build timestamp is taken BEFORE the rebuild runs, so files edited while
// the build is in progress are picked up on the next poll instead of being
// lost (GO-025).
func watchIteration(dirs []string, sigCache *fileSigCache, lastBuild time.Time, lastSig string, rebuild func()) (time.Time, string) {
	if !hasChanges(dirs, lastBuild) {
		return lastBuild, lastSig
	}
	sig := sigCache.signature(dirs)
	if sig == lastSig {
		// mtime changed but bytes did not — skip the rebuild (PLAT-006).
		return time.Now(), lastSig
	}
	buildStart := time.Now()
	rebuild()
	return buildStart, sig
}

// watchDirs returns the directories watched for changes: content, templates,
// data, every extra Markdown root (CONTENT-002) — and the static roots (#235).
// static_dir is where the files somebody edits most often while watching live
// end up — the stylesheet, the script, the logo — and since 1.8.51 it is also
// where the MCP media tools write, so an assistant swapping a picture over MCP
// changes a file the watcher otherwise cannot see. "Save and look" has to be
// true for these files too.
func watchDirs(cfg *config.Config) []string {
	dirs := []string{cfg.ContentDir, cfg.TemplatesDir}
	if cfg.DataDir != "" {
		dirs = append(dirs, cfg.DataDir)
	}
	if cfg.StaticDir != "" {
		dirs = append(dirs, cfg.StaticDir)
	}
	for _, src := range cfg.ContentSources {
		if p := strings.TrimSpace(src.Path); p != "" {
			dirs = append(dirs, p)
		}
	}
	for _, src := range cfg.StaticSources {
		if p := strings.TrimSpace(src.Path); p != "" {
			dirs = append(dirs, p)
		}
	}
	// The résumé file, which may live outside every directory above (#378).
	// A walk of a file visits just that file, so the file itself is watched,
	// not its directory — which may be the project root and the output.
	if p := strings.TrimSpace(cfg.Resume.File); p != "" {
		dirs = append(dirs, p)
	}
	return dirs
}

// runMddbWatchLoop continuously polls the MDDB checksum and rebuilds on change.
//
// stop ends the loop, exactly as it does for runWatchLoop beside it: a nil
// channel never fires, which is the main command's case, where the loop ends
// with the process. Without it the loop had no exit at all, which made it
// impossible to own from anywhere else — and impossible to test.
func runMddbWatchLoop(genCfg generator.Config, cfg *config.Config, stop <-chan struct{}) {
	client, err := mddb.NewMddbClient(mddb.ClientConfig{
		URL:       cfg.Mddb.URL,
		Protocol:  cfg.Mddb.Protocol,
		APIKey:    cfg.Mddb.APIKey,
		Timeout:   cfg.Mddb.Timeout,
		BatchSize: cfg.Mddb.BatchSize,
		AllowHTTP: cfg.Mddb.AllowHTTP,
	})
	if err != nil {
		errf("❌ Error creating MDDB client: %v\n", err)
		return
	}

	collections := cfg.Mddb.Collections()
	interval := cfg.Mddb.WatchInterval
	if interval <= 0 {
		interval = 30
	}

	if !cfg.Quiet {
		fmt.Printf("👀 Watching MDDB collection '%s' for changes (interval: %ds)...\n",
			strings.Join(collections, "', '"), interval)
	}

	var lastChecksum string

	// Get initial checksum
	checksumResp, err := mddbChecksum(client, collections)
	if err != nil {
		errf("⚠️  Could not get initial checksum: %v\n", err)
	} else {
		lastChecksum = checksumResp.Checksum
		if !cfg.Quiet {
			fmt.Printf("   📋 Initial checksum: %s (%d documents)\n",
				lastChecksum, checksumResp.DocumentCount)
		}
	}

	for {
		select {
		case <-stop:
			return
		case <-time.After(time.Duration(interval) * time.Second):
		}

		checksumResp, err := mddbChecksum(client, collections)
		if err != nil {
			if !cfg.Quiet {
				errf("⚠️  Checksum check failed: %v\n", err)
			}
			continue
		}

		if checksumResp.Checksum != lastChecksum {
			if !cfg.Quiet {
				fmt.Printf("\n🔄 MDDB content changed! Checksum: %s → %s (%d docs)\n",
					lastChecksum, checksumResp.Checksum, checksumResp.DocumentCount)
			}
			lastChecksum = checksumResp.Checksum
			rebuildOnChange(genCfg, cfg)
		}
	}
}

// mddbChecksum is one checksum over every collection the build reads, so a
// change in any of them rebuilds (#361). A single collection reports its own
// checksum unchanged.
func mddbChecksum(client mddb.MddbClient, collections []string) (*mddb.ChecksumResponse, error) {
	if len(collections) == 1 {
		return client.Checksum(collections[0])
	}
	sums := make([]string, 0, len(collections))
	total := 0
	for _, c := range collections {
		resp, err := client.Checksum(c)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", c, err)
		}
		sums = append(sums, resp.Checksum)
		total += resp.DocumentCount
	}
	return &mddb.ChecksumResponse{Checksum: strings.Join(sums, "+"), DocumentCount: total}, nil
}

// rebuildOnChange handles rebuilding when changes are detected. It no longer
// returns a completion timestamp: the watch loop stamps lastBuild before the
// build starts so mid-build edits are not lost (GO-025).
func rebuildOnChange(genCfg generator.Config, cfg *config.Config) {
	if !cfg.Quiet {
		fmt.Println("\n🔄 Changes detected! Rebuilding...")
	}
	// Pages that failed to render do not fail a warn build, but the author must
	// still see them: the overlay shows them instead of a silent reload (#487).
	var templateErrors []string
	genCfg.OnTemplateErrors = func(messages []string) { templateErrors = messages }
	if err := build(genCfg, cfg); err != nil {
		notifyBuildError(err.Error()) // show the error overlay in connected browsers
		if !cfg.Quiet {
			errf("❌ Build error: %v\n", err)
			fmt.Println("⚠️  Fix the issue and save to retry...")
		}
	} else {
		// The generated _redirects/_headers changed with everything else, so
		// the running server re-reads them here rather than waiting for a
		// config edit or a restart (#181).
		republishOutputRules(cfg)
		reportRebuilt(cfg, templateErrors)
	}
	if !cfg.Quiet {
		fmt.Println("👀 Watching for changes...")
	}
}

// reportRebuilt ends a successful watch rebuild: browsers reload, unless pages
// failed to render, in which case the overlay lists them and the page stays put
// so the message is not wiped by the reload (#487).
func reportRebuilt(cfg *config.Config, templateErrors []string) {
	if len(templateErrors) == 0 {
		notifyReload() // refresh connected browsers (no-op unless --auto-reload)
		if !cfg.Quiet {
			fmt.Printf("✅ Rebuilt successfully\n")
		}
		return
	}
	notifyBuildError(fmt.Sprintf("%d page(s) failed to render:\n%s", len(templateErrors), strings.Join(templateErrors, "\n")))
	if !cfg.Quiet {
		fmt.Printf("⚠️  Rebuilt with %d page(s) that failed to render\n", len(templateErrors))
	}
}

// configFlag selects the configuration file; it is consumed by loadConfig before
// the regular flag parsing runs.
const configFlag = "--config"

// loadConfig loads configuration from file or returns defaults
func loadConfig(args []string) *config.Config {
	cfg, err := loadConfigFile(configPathOf(args))
	if err != nil {
		errf("❌ Error loading config: %v\n", err)
		os.Exit(1)
	}
	return cfg
}

// configPathOf resolves which configuration file a run uses: an explicit
// --config, else the auto-detected default, else "" for a flags-only run.
func configPathOf(args []string) string {
	for i, arg := range args {
		if strings.HasPrefix(arg, configFlag+"=") {
			return strings.TrimPrefix(arg, configFlag+"=")
		} else if arg == configFlag && i+1 < len(args) {
			return args[i+1]
		}
	}
	return config.FindConfigFile()
}

// loadConfigFile loads a config file, or returns the defaults when path is empty.
// Unlike loadConfig it reports errors instead of exiting, so the watcher can keep
// running on a broken edit (#70).
func loadConfigFile(path string) (*config.Config, error) {
	if path == "" {
		return config.DefaultConfig(), nil
	}
	return config.Load(path)
}

// validateRequiredFields validates and populates required config fields
func validateRequiredFields(args []string, cfg *config.Config) {
	positionalArgs := positionalArgsOf(args)
	// GO-053: never swallow extra positionals silently — they are almost always
	// a mistyped flag form (e.g. "--paginate 10" works, but a typo would not).
	if len(positionalArgs) > 3 {
		errf("⚠️  Ignoring unexpected positional arguments: %s\n",
			strings.Join(positionalArgs[3:], " "))
	}
	// content_sources can supply the whole site, in which case there is no
	// primary source tree to name (CONTENT-002).
	sourceOptional := len(cfg.ContentSources) > 0
	if (cfg.Source != "" || sourceOptional) && cfg.Template != "" && cfg.Domain != "" {
		return
	}

	if len(positionalArgs) >= 3 {
		cfg.Source = positionalArgs[0]
		cfg.Template = positionalArgs[1]
		cfg.Domain = positionalArgs[2]
	} else if sourceOptional && len(positionalArgs) == 2 {
		// ssg --content-source=docs <template> <domain>
		cfg.Template = positionalArgs[0]
		cfg.Domain = positionalArgs[1]
	} else if (cfg.Source == "" && !sourceOptional) || cfg.Template == "" || cfg.Domain == "" {
		reportMissingSettings(cfg, sourceOptional)
		// Point at --help rather than dumping the whole thing after the error.
		errln("   Run `ssg --help` for options, `ssg --version` for the version.")
		errf("   ssg %s · %s\n", Version, licenseLine())
		os.Exit(1)
	}
}

// reportMissingSettings names exactly which required settings are missing and
// where they can come from, before the usage text. Printing usage alone (the
// previous behaviour) left the reader to diff three values against a wall of
// flags — and said nothing when a config file WAS loaded but a key in it was
// spelled wrong or belonged to a newer ssg (UX-002).
func reportMissingSettings(cfg *config.Config, sourceOptional bool) {
	var missing []string
	if cfg.Source == "" && !sourceOptional {
		missing = append(missing, "source")
	}
	if cfg.Template == "" {
		missing = append(missing, "template")
	}
	if cfg.Domain == "" {
		missing = append(missing, "domain")
	}
	errf("❌ Missing required setting(s): %s\n", strings.Join(missing, ", "))

	if path := config.FindConfigFile(); path != "" {
		errf("   Config file in use: %s\n", path)
		errf("   Values it provided: source=%q template=%q domain=%q\n",
			cfg.Source, cfg.Template, cfg.Domain)
		if cfg.Source == "" && !sourceOptional {
			errln("   A site with no `source:` needs `content_sources:` (ssg 1.8.10+)" +
				" — an older ssg ignores that key, which looks exactly like this.")
		}
	} else {
		errln("   No .ssg.yaml/.ssg.toml/.ssg.json found in the current directory.")
	}
	errf("   Pass them positionally (ssg %s) or set them in the config file.\n\n",
		strings.Join(missing, " "))
}

// positionalArgsOf extracts positional arguments, skipping flags and the values
// consumed by space-separated value flags so e.g. "--engine go" never leaks "go"
// into <source>/<template>/<domain> (GO-036, GO-053).
func positionalArgsOf(args []string) []string {
	known := valueFlags()
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") {
			positional = append(positional, arg)
			continue
		}
		if !strings.Contains(arg, "=") && known[arg] && i+1 < len(args) {
			i++ // skip the flag's value (GO-036)
		}
	}
	return positional
}

// setupTemplateEngine validates the template engine and deploy target, exiting on error.
func setupTemplateEngine(cfg *config.Config) {
	if err := validateTemplateEngine(cfg); err != nil {
		errf("❌ Error: %v\n", err)
		os.Exit(1)
	}
	if cfg.Deploy != "" && !deploy.Supported(cfg.Deploy) {
		errf("❌ Error: unknown --deploy provider %q (supported: %s)\n",
			cfg.Deploy, strings.Join(deploy.SupportedProviders(), ", "))
		os.Exit(1)
	}

	if cfg.Engine != "" && !cfg.Quiet {
		fmt.Printf("🔧 Using template engine: %s\n", cfg.Engine)
	}
}

// validateTemplateEngine checks that the requested template engine is supported.
// All four back-ends now render for real (GO-007): the generator loads the theme's
// templates through the selected engine. Alt-engine themes must be authored in
// that engine's syntax (pongo2/mustache/handlebars have no Go FuncMap/inheritance).
func validateTemplateEngine(cfg *config.Config) error {
	if cfg.Engine == "" {
		return nil
	}
	switch strings.ToLower(cfg.Engine) {
	case engine.EngineGo,
		engine.EnginePongo2, "jinja2", "django",
		engine.EngineMustache,
		engine.EngineHandlebars, "hbs":
		return nil
	default:
		return fmt.Errorf("unknown template engine: %s (supported: go, pongo2, mustache, handlebars)", cfg.Engine)
	}
}

// downloadOnlineTheme downloads theme from URL if specified
func downloadOnlineTheme(cfg *config.Config) {
	if cfg.OnlineTheme == "" {
		return
	}

	themeDir := filepath.Join(cfg.TemplatesDir, cfg.Template)
	if !cfg.Quiet {
		fmt.Printf("🌐 Downloading theme from: %s\n", cfg.OnlineTheme)
	}

	if err := theme.Download(cfg.OnlineTheme, themeDir, cfg.OnlineThemeSHA256); err != nil {
		errf("❌ Error downloading theme: %v\n", err)
		os.Exit(1)
	}
}

// createGeneratorConfig creates generator.Config from app config
// buildAIClient constructs the build-time AI client from config, or nil when no
// models are declared (the [ai …] shortcode then resolves to its fallback).
func buildAIClient(cfg config.AIConfig) *ai.Client {
	if len(cfg.Models) == 0 {
		return nil
	}
	models := make(map[string]ai.Model, len(cfg.Models))
	for name, m := range cfg.Models {
		models[name] = ai.Model{
			URL: m.URL, Key: m.Key, Model: m.Model, System: m.System,
			MaxTokens: m.MaxTok, Temperature: m.Temp,
		}
	}
	agents := make(map[string]ai.Agent, len(cfg.Agents))
	for name, a := range cfg.Agents {
		agents[name] = ai.Agent{
			Model: a.Model, System: a.System,
			Rules: a.Rules, Skills: a.Skills,
			MaxTokens: a.MaxTok, Temperature: a.Temp,
		}
	}
	timeout, _ := time.ParseDuration(cfg.Timeout) // 0 on error/empty ⇒ client default
	return ai.New(models, agents, cfg.DefaultModel, cfg.DefaultAgent, cfg.CacheDir, timeout)
}

// buildNotifier constructs the post-publish notifier, or nil when --notify is
// off or no destinations are declared (so builds never announce by accident).
func buildNotifier(cfg *config.Config) *notify.Notifier {
	if !cfg.Notify || len(cfg.Notifications) == 0 {
		return nil
	}
	dests := make([]notify.Dest, 0, len(cfg.Notifications))
	for _, d := range cfg.Notifications {
		dests = append(dests, notify.Dest{
			Name: d.Name, URL: d.URL, Method: d.Method,
			Headers: d.Headers, AllowPrivate: d.AllowPrivate,
		})
	}
	return notify.New(dests, cfg.NotifyState)
}

func createGeneratorConfig(cfg *config.Config) generator.Config {
	// Every build path meets here — a plain build, a watch reload and `migrate`
	// — and it is the last point before the domain becomes every canonical URL
	// the site publishes. Late enough that the positional argument has been
	// applied, which the flag parser runs too early to see (#162).
	normalizeDomain(cfg)

	// Convert shortcodes from config to generator format
	shortcodes := make([]generator.Shortcode, len(cfg.Shortcodes))
	for i, sc := range cfg.Shortcodes {
		shortcodes[i] = generator.Shortcode{
			Name:     sc.Name,
			Type:     sc.Type,
			Template: sc.Template,
			Title:    sc.Title,
			Text:     sc.Text,
			Url:      sc.Url,
			Logo:     sc.Logo,
			Legal:    sc.Legal,
			Ranking:  sc.Ranking,
			Tags:     sc.Tags,
			Data:     sc.Data,
		}
	}

	return generator.Config{
		Source:                 cfg.Source,
		Template:               cfg.Template,
		Domain:                 cfg.Domain,
		ContentDir:             cfg.ContentDir,
		TemplatesDir:           cfg.TemplatesDir,
		OutputDir:              cfg.OutputDir,
		MinifyHTMLKeepComments: cfg.MinifyHTMLKeepComments,
		SiteGraph:              cfg.SiteGraph,
		Version:                Version,
		Marketing:              cfg.Marketing,
		SitemapOff:             cfg.SitemapOff,
		Sitemaps:               cfg.Sitemaps,
		SitemapMaxURLs:         cfg.SitemapMaxURLs,
		SitemapLastmodFormat:   cfg.SitemapLastmodFormat,
		RobotsOff:              cfg.RobotsOff,
		RobotsRules:            robotsRulesOf(cfg),
		NotFoundOff:            cfg.NotFoundOff,
		Deploy:                 cfg.Deploy,
		PrettyHTML:             cfg.PrettyHTML,
		PostURLFormat:          cfg.PostURLFormat,
		PageFormat:             cfg.PageFormat,
		RelativeLinks:          cfg.RelativeLinks,
		BasePath:               config.ResolveBasePath(cfg.BasePath, cfg.Domain),
		NoAutolinkLists:        cfg.AutolinkListItems != nil && !*cfg.AutolinkListItems,
		NoHostFiles:            cfg.HostFiles != nil && !*cfg.HostFiles,
		Shortcodes:             shortcodes,
		ShortcodeBrackets:      cfg.ShortcodeBrackets,
		MinifyHTML:             cfg.MinifyHTML,
		MinifyCSS:              cfg.MinifyCSS,
		MinifyJS:               cfg.MinifyJS,
		DropLegalComments:      cfg.MinifyKeepLegalComments != nil && !*cfg.MinifyKeepLegalComments,
		SourceMap:              cfg.SourceMap,
		Clean:                  cfg.Clean,
		Quiet:                  cfg.Quiet,
		Engine:                 cfg.Engine,
		Variables:              cfg.Variables,
		PagesPath:              cfg.PagesPath,
		PostsPath:              cfg.PostsPath,
		StaticDir:              cfg.StaticDir,
		DataDir:                cfg.DataDir,
		RewriteMdLinks:         cfg.RewriteMdLinks == nil || *cfg.RewriteMdLinks, // default on (#1.8.15)
		StripMdLinkText:        cfg.StripMdLinkText,
		MarkdownPublish:        cfg.MarkdownPublish,
		LLMsTxt:                cfg.LLMsTxt,
		CleanSpecialChars:      cfg.CleanSpecialChars,
		OutputEncoding:         cfg.OutputEncoding,
		OutputEncodingSections: cfg.OutputEncodingSections,
		HomePagesLimit:         cfg.HomePagesLimit,
		HomePostsLimit:         cfg.HomePostsLimit,
		PreserveSlugCase:       cfg.PreserveSlugCase,
		SlugTransliterate:      cfg.SlugTransliterate,
		Permalinks:             cfg.Permalinks,
		LastmodFromGit:         cfg.LastmodFromGit,
		Fingerprint:            cfg.Fingerprint,
		SCSS:                   cfg.SCSS,
		SassBinary:             cfg.SassBinary,
		Timezone:               cfg.Timezone,
		LanguageTimezones:      cfg.LanguageTimezones,
		Math:                   cfg.Math,
		Paginate:               cfg.Paginate,
		Languages:              cfg.Languages,
		DefaultLanguage:        cfg.DefaultLanguage,
		LanguageConfigs:        cfg.LanguageConfigs,
		LanguageSections:       cfg.LanguageSections,
		I18n:                   cfg.I18n,
		Taxonomies:             cfg.Taxonomies,
		ExternalSources:        cfg.ExternalSources,
		Hooks:                  cfg.Hooks,
		Feed:                   cfg.Feed,
		FeedItems:              cfg.FeedItems,
		FeedFullContent:        cfg.FeedFullContent,
		Highlight:              cfg.Highlight,
		HighlightStyle:         cfg.HighlightStyle,
		HighlightLineNumbers:   cfg.HighlightLineNumbers,
		Mermaid:                cfg.Mermaid,
		MermaidTheme:           cfg.MermaidTheme,
		MermaidBackground:      cfg.MermaidBackground,
		MermaidSrc:             cfg.MermaidSrc,
		MathSrc:                cfg.MathSrc,
		TOC:                    cfg.TOC,
		TOCDepth:               cfg.TOCDepth,
		SEO:                    cfg.SEO,
		Analytics:              cfg.Analytics,
		DateArchives:           cfg.DateArchives,
		TypeArchives:           cfg.TypeArchives,
		SanitizeOutput:         cfg.SanitizeOutput,
		ImageMetadata:          cfg.ImageMetadata,
		WebPQuality:            cfg.WebPQuality,
		AVIFQuality:            cfg.AVIFQuality,
		Schema:                 cfg.Schema,
		SchemaDefaults:         cfg.SchemaDefaults,
		ContentSchemas:         cfg.ContentSchemas,
		Strict:                 cfg.Strict,
		RouteManifest:          cfg.RouteManifest,
		BuildReport:            cfg.BuildReport,
		Profile:                cfg.Profile,
		AnalyticsIDs:           cfg.AnalyticsIDs,
		ComponentsDir:          cfg.ComponentsDir,
		RenderHooks:            cfg.RenderHooks,
		Versions:               generator.VersionsConfig{NoindexOld: cfg.Versions.NoindexOld},
		EditMode:               cfg.Edit,
		BuildWorkers:           buildWorkers(cfg),
		AI:                     buildAIClient(cfg.AI),
		Audio:                  buildAudioOptions(cfg),
		Listen:                 buildListenOptions(cfg.Listen),
		Print:                  buildPrintOptions(cfg.Print),
		CookMode:               buildCookModeOptions(cfg.CookMode),
		HeadingAnchors:         generator.HeadingAnchorsOptions(cfg.HeadingAnchors),
		OGCards:                buildOGCardOptions(cfg.OGCards),
		WebPush:                generator.WebPushOptions(cfg.WebPush),
		Breadcrumbs:            buildBreadcrumbOptions(cfg.Breadcrumbs),
		Notify:                 buildNotifier(cfg),
		CheckLinks:             cfg.CheckLinks,
		CheckLinksIgnore:       cfg.CheckLinksIgnore,
		PendingImageFormats:    pendingImageFormats(cfg),
		PostsPage:              cfg.PostsPage,
		Title:                  cfg.Title,
		Description:            cfg.Description,
		Colors:                 cfg.Colors,
		CheckImages:            cfg.CheckImages,
		CheckMarkup:            cfg.CheckMarkup,
		CheckMeta:              cfg.CheckMeta,
		CheckSchema:            cfg.CheckSchema,
		CheckSchemaRecommended: cfg.CheckSchemaRecommended,
		CheckACP:               cfg.CheckACP,
		CheckUCP:               cfg.CheckUCP,
		CheckConsent:           cfg.CheckConsent,
		CheckConsentAllow:      cfg.CheckConsentAllow,
		RecipeHeadings:         cfg.RecipeHeadings,
		CheckOrphans:           cfg.CheckOrphans,
		CheckRedirects:         cfg.CheckRedirects,
		CheckAPI:               cfg.CheckAPI,
		APIDocs:                buildAPIDocsOptions(cfg.APIDocs),
		Resume:                 generator.ResumeOptions(cfg.Resume),
		WebStories:             buildWebStoriesOptions(cfg),
		Story:                  buildStoryOptions(cfg.Story),
		PrettyURLs:             cfg.PrettyURLs,
		ContentExclude:         cfg.ContentExclude,
		SitemapPruneCanonical:  cfg.SitemapPruneCanonical,
		StaticSources:          cfg.StaticSources,
		Feeds:                  cfg.Feeds,
		FeedAutodiscovery:      cfg.FeedAutodiscovery,
		Attribution:            cfg.Attribution,
		MetaLimits:             cfg.MetaLimits,
		Bundles:                cfg.Bundles,
		Outputs:                cfg.Outputs,
		OutputsPerType:         cfg.OutputsPerType,
		Incremental:            cfg.Incremental,
		MarkdownCache:          cfg.MarkdownCacheEnabled(),
		CacheDir:               ".ssg-cache",
		ConfigPath:             configPathOf(os.Args[1:]),
		OutputsCustom:          toGeneratorOutputs(cfg.OutputsCustom),
		SearchIndex:            cfg.SearchIndex,
		WebMCP:                 cfg.WebMCP,
		SanitizeHTML:           cfg.SanitizesHTML(),
		ShortcodeErrors:        cfg.ShortcodeErrors,
		ContentSources:         contentSourcesOf(cfg),
		LinkRewrites:           cfg.LinkRewrites,
		AutoExcerpt:            cfg.AutoExcerpt,
		FlatPosts:              cfg.FlatPosts,
		Headers:                cfg.Headers,
		HeadersDefaultsOff:     cfg.HeadersDefaultsOff,
		Redirects:              redirectsOf(cfg),
		// aliases produce meta-refresh stubs by default; alias_stubs: false
		// keeps only the _redirects 301s (GO-063).
		AliasStubsOff:   cfg.AliasStubs != nil && !*cfg.AliasStubs,
		Workers:         workersOf(cfg),
		Modules:         modulesOf(cfg),
		CheckModules:    cfg.CheckModules,
		AdminTheme:      adminThemeOf(cfg.AdminTheme),
		CheckAdminTheme: cfg.CheckAdminTheme,
		CheckTemplates:  cfg.CheckTemplates,
		Mddb: generator.MddbConfig{
			Enabled:    cfg.Mddb.Enabled,
			URL:        cfg.Mddb.URL,
			Protocol:   cfg.Mddb.Protocol,
			APIKey:     cfg.Mddb.APIKey,
			Collection: cfg.Mddb.Collection,
			Lang:       cfg.Mddb.Lang,
			Timeout:    cfg.Mddb.Timeout,
			BatchSize:  cfg.Mddb.BatchSize,
			AllowHTTP:  cfg.Mddb.AllowHTTP,
			Sources:    mddbSourcesOf(cfg),
		},
	}
}

// redirectsOf converts config redirect rules into the generator's own type,
// keeping the two packages decoupled (same pattern as contentSourcesOf) (GO-063).
func redirectsOf(cfg *config.Config) []generator.RedirectRule {
	if len(cfg.Redirects) == 0 {
		return nil
	}
	out := make([]generator.RedirectRule, 0, len(cfg.Redirects))
	for _, r := range cfg.Redirects {
		out = append(out, generator.RedirectRule{From: r.From, To: r.To, Status: r.Status, Force: r.Force})
	}
	return out
}

// workersOf converts the resolved worker list (plural `workers:`, or the
// singular `worker:` for back-compat) into the generator's type, keeping the
// two packages decoupled (same pattern as contentSourcesOf) (GO-065, GO-076).
func workersOf(cfg *config.Config) []generator.WorkerConfig {
	resolved := cfg.ResolvedWorkers()
	if len(resolved) == 0 {
		return nil
	}
	out := make([]generator.WorkerConfig, 0, len(resolved))
	for _, w := range resolved {
		out = append(out, generator.WorkerConfig{
			Name:           w.Name,
			Dir:            w.Dir,
			Source:         w.Source,
			Auth:           fetch.Auth(w.Auth),
			Mode:           w.Mode,
			RoutesInclude:  w.RoutesInclude,
			RoutesExclude:  w.RoutesExclude,
			WranglerConfig: w.WranglerConfig,
		})
	}
	return out
}

// modulesOf converts `modules:` into the generator's type (GO-144), keeping
// the two packages decoupled like workersOf.
func modulesOf(cfg *config.Config) []modules.Ref {
	if len(cfg.Modules) == 0 {
		return nil
	}
	out := make([]modules.Ref, 0, len(cfg.Modules))
	for _, m := range cfg.Modules {
		out = append(out, modules.Ref{ID: m.ID, URL: m.URL, Dir: m.Dir})
	}
	return out
}

// adminThemeOf converts `admin_theme:` into the build's type (GO-152),
// keeping the packages decoupled like workersOf; nil stays nil.
func adminThemeOf(t *config.AdminThemeConfig) *admintheme.Config {
	if t == nil {
		return nil
	}
	out := &admintheme.Config{Name: t.Name, Logo: t.Logo, LogoDark: t.LogoDark, Main: t.Main, Accent: t.Accent,
		Font: t.Font, FontBody: t.FontBody, Tokens: t.Tokens}
	for _, f := range t.FontFiles {
		out.FontFiles = append(out.FontFiles, admintheme.FontFileConfig{Family: f.Family, Src: f.Src, Weight: f.Weight, Style: f.Style})
	}
	return out
}

// contentSourcesOf converts the configured extra Markdown roots into the
// generator's own type, keeping the two packages free of a shared dependency
// (the same pattern as MddbConfig above). CONTENT-002.
// mddbSourcesOf maps mddb.sources onto the generator's own type (#361).
func mddbSourcesOf(cfg *config.Config) []generator.MddbSource {
	if len(cfg.Mddb.Sources) == 0 {
		return nil
	}
	out := make([]generator.MddbSource, 0, len(cfg.Mddb.Sources))
	for _, src := range cfg.Mddb.Sources {
		out = append(out, generator.MddbSource{
			Collection: src.Collection,
			Filter:     src.Filter,
			Type:       src.Type,
			Section:    src.Section,
		})
	}
	return out
}

func contentSourcesOf(cfg *config.Config) []generator.ContentSource {
	if len(cfg.ContentSources) == 0 {
		return nil
	}
	out := make([]generator.ContentSource, 0, len(cfg.ContentSources))
	for _, src := range cfg.ContentSources {
		out = append(out, generator.ContentSource{
			Path:     src.Path,
			Type:     src.Type,
			Category: src.Category,
		})
	}
	return out
}

// robotsRulesOf converts the config's robots rules into the generator's own
// type, keeping the two packages decoupled (same pattern as contentSourcesOf).
func robotsRulesOf(cfg *config.Config) []generator.RobotsRule {
	if len(cfg.RobotsRules) == 0 {
		return nil
	}
	out := make([]generator.RobotsRule, 0, len(cfg.RobotsRules))
	for _, r := range cfg.RobotsRules {
		out = append(out, generator.RobotsRule{
			UserAgent:  r.UserAgent,
			Allow:      r.Allow,
			Disallow:   r.Disallow,
			CrawlDelay: r.CrawlDelay,
		})
	}
	return out
}

func parseFlags(args []string, cfg *config.Config) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		// --version and --help exit inside parseSpecialFlags, so it only ever
		// returns false; a separate `continue` for it could never run.
		if parseBoolFlags(arg, cfg) || parseSpecialFlags(arg) {
			continue
		}
		i += parseValueFlags(args, i, cfg)
	}
	if cfg.WatchRunner != "" && !config.RunnerDisabled(cfg.WatchRunner) {
		cfg.Watch = true
	}
	warnUnknownFlags(args, cfg)
}

// parseBoolFlags handles boolean flags, returns true if flag was handled. Simple
// on/off toggles are table-driven (name → target field) to keep this small and DRY.
func parseBoolFlags(arg string, cfg *config.Config) bool {
	if arg == "--build-report" { // bare: the default file (#338)
		cfg.BuildReport = generator.DefaultBuildReport
		return true
	}
	if arg == "--auto-reload" || arg == "--no-auto-reload" { // *bool: on by default in --watch
		v := arg == "--auto-reload"
		cfg.AutoReload = &v
		return true
	}
	if arg == markdownCacheFlag || arg == noMarkdownCacheFlag { // *bool, off by default (#270)
		v := arg == markdownCacheFlag
		cfg.MarkdownCache = &v
		return true
	}
	if runner, ok := watchRunnerFlags()[arg]; ok {
		selectWatchRunner(cfg, runner, "", "")
		return true
	}
	if arg == "--profile" { // bare form reports on stdout; --profile=json writes the file
		cfg.Profile = generator.ProfileText
		return true
	}
	if target, ok := bareCheckFlags(cfg)[arg]; ok {
		*target = "warn"
		return true
	}
	if arg == "--no-check-markup" { // the one check that is on by default (#127)
		cfg.CheckMarkup = ""
		return true
	}
	// Deprecated: SEO injection is opt-in since v1.8.2, so this only matters to
	// turn off a config's `seo: true` from the command line (#374).
	if arg == "--seo-off" {
		cfg.SEO = false
		return true
	}
	return parseBoolTarget(arg, cfg)
}

// parseBoolTarget sets an on/off option from `--name` (on) or `--name=true|false`,
// so an explicit flag beats the config file in both directions (#497).
func parseBoolTarget(arg string, cfg *config.Config) bool {
	name, raw, hasValue := strings.Cut(arg, "=")
	target, ok := boolFlagTargets(cfg)[name]
	if !ok {
		return false
	}
	value := true
	if hasValue {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return false
		}
		value = parsed
	}
	if !value {
		splitMinifyAll(cfg, name)
	}
	*target = value
	return true
}

// minifyParts are the options minify_all switches on together.
var minifyParts = []string{"--minify-html", "--minify-css", "--minify-js"}

// splitMinifyAll lets an explicit "off" flag beat minify_all (#497).
// applyMinifyAll runs after the flags and would switch the option back on,
// so minify_all is resolved into its three parts here and then dropped:
// `--minify-html=false` with `minify_all: true` keeps CSS and JS minified,
// and `--minify-all=false` turns all three off.
func splitMinifyAll(cfg *config.Config, name string) {
	if !cfg.MinifyAll {
		return
	}
	if name == "--minify-all" {
		cfg.MinifyHTML, cfg.MinifyCSS, cfg.MinifyJS = false, false, false
		return
	}
	if slices.Contains(minifyParts, name) {
		applyMinifyAll(cfg)
		cfg.MinifyAll = false
	}
}

// watchRunnerFlags are the convenience spellings that both select a runner and
// turn watching on.
func watchRunnerFlags() map[string]string {
	return map[string]string{
		"--wrangler": "wrangler", "-wrangler": "wrangler",
		"--workerd": "workerd", "-workerd": "workerd",
	}
}

// bareCheckFlags are the checks whose bare flag means "warn". Each also takes
// an explicit level as --check-x=strict, which the equals-flag parser handles;
// listing them here is what keeps six near-identical branches from being
// written out, and what makes adding the seventh a one-line change.
func bareCheckFlags(cfg *config.Config) map[string]*string {
	return map[string]*string{
		"--check-links":     &cfg.CheckLinks,
		"--check-images":    &cfg.CheckImages, // #75
		"--check-meta":      &cfg.CheckMeta,   // #76
		"--check-schema":    &cfg.CheckSchema, // #111
		"--check-acp":       &cfg.CheckACP,    // GO-162
		"--check-ucp":       &cfg.CheckUCP,    // GO-166
		"--check-consent":   &cfg.CheckConsent,
		"--check-orphans":   &cfg.CheckOrphans,   // #77
		"--check-redirects": &cfg.CheckRedirects, // #87
		// On at "warn" by default (#127); the bare flag says so explicitly
		// rather than being refused as unknown (#374).
		"--check-markup": &cfg.CheckMarkup,
	}
}

// selectWatchRunner enables watch mode for a runner, optionally recording where
// the runner's config file lives (field "config") or which directory it runs in
// (field "dir"). An empty value leaves any previously configured one untouched,
// so --wrangler-config=X --wrangler stays coherent whatever the flag order,
// and --wrangler-dir + --wrangler-config combine (GO-054).
func selectWatchRunner(cfg *config.Config, runner, field, value string) {
	cfg.WatchRunner = runner
	cfg.Watch = true
	if value == "" {
		return
	}
	switch field {
	case "config":
		cfg.WatchRunnerConfig = value
	case "dir":
		cfg.WatchRunnerDir = value
	}
}

// parseSpecialFlags handles --version and --help. Both print and exit, so the
// only value it ever returns is false: "not special, keep parsing".
func parseSpecialFlags(arg string) bool {
	switch arg {
	case "--version", "-v":
		// The first line stays as scripts parse it; the license follows.
		fmt.Printf("ssg version %s\n", Version)
		fmt.Println(licenseLine())
		os.Exit(0)
	case "--license":
		writeLicense(os.Stdout)
		os.Exit(0)
	case "--help", "-h":
		printUsage()
		os.Exit(0)
	}
	return false
}

// parseValueFlags handles flags with values, returns number of args to skip
func parseValueFlags(args []string, i int, cfg *config.Config) int {
	arg := args[i]
	skip := 0

	// Handle --flag=value format
	if strings.Contains(arg, "=") {
		parseEqualFlags(arg, cfg)
		return 0
	}

	// Handle --flag value format
	skip = parseSeparateValueFlags(args, i, cfg)
	return skip
}

// parseIntList parses a comma-separated list of positive integers (e.g. "480,960").
// Invalid or non-positive entries are skipped.
func parseIntList(s string) []int {
	var out []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if n, err := strconv.Atoi(part); err == nil && n > 0 {
			out = append(out, n)
		}
	}
	return out
}

// splitCSV splits a comma-separated string into trimmed, non-empty tokens.
func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// setPermalink records a permalink pattern for a content type, initializing the map.
func setPermalink(cfg *config.Config, typ, pattern string) {
	if pattern == "" {
		return
	}
	if cfg.Permalinks == nil {
		cfg.Permalinks = make(map[string]string)
	}
	cfg.Permalinks[typ] = pattern
}

// stringEqualFlags maps simple "--flag=" prefixes to the string field they set,
// keeping parseEqualFlags free of one near-identical case per plain string option.
func stringEqualFlags(cfg *config.Config) map[string]*string {
	return map[string]*string{
		"--host=":                &cfg.Host,
		"--tls-cert=":            &cfg.TLSCert,
		"--tls-key=":             &cfg.TLSKey,
		"--tls-domain=":          &cfg.TLSDomain,
		domainFlag + "=":         &cfg.Domain, // #439; resolveDomain makes it win over the positional
		"--mem-limit=":           &cfg.Resources.Memory,
		"--content-dir=":         &cfg.ContentDir,
		"--templates-dir=":       &cfg.TemplatesDir,
		"--output-dir=":          &cfg.OutputDir,
		"--static-dir=":          &cfg.StaticDir,
		"--data-dir=":            &cfg.DataDir,
		"--image-sizes-attr=":    &cfg.ImageSizesAttr,
		"--sass-binary=":         &cfg.SassBinary,
		"--highlight-style=":     &cfg.HighlightStyle,
		"--profile-pprof=":       &cfg.ProfilePprof,
		"--components-dir=":      &cfg.ComponentsDir,
		"--default-language=":    &cfg.DefaultLanguage,
		"--timezone=":            &cfg.Timezone,
		"--engine=":              &cfg.Engine,
		"--online-theme=":        &cfg.OnlineTheme,
		"--online-theme-sha256=": &cfg.OnlineThemeSHA256,
		"--post-url-format=":     &cfg.PostURLFormat,
		"--deploy=":              &cfg.Deploy,
		"--deploy-project=":      &cfg.DeployProject,
		"--deploy-branch=":       &cfg.DeployBranch,
		"--deploy-target=":       &cfg.DeployTarget,
		"--mddb-key=":            &cfg.Mddb.APIKey,
		"--mddb-collection=":     &cfg.Mddb.Collection,
		"--mddb-lang=":           &cfg.Mddb.Lang,
		"--external-source=":     &cfg.ExternalSources.Only,
		"--watch-runner=":        &cfg.WatchRunner,
		// Runner-agnostic spellings; --wrangler-config/--wrangler-dir (and the
		// workerd pair) are the convenience forms that also select the runner.
		"--watch-runner-config=": &cfg.WatchRunnerConfig,
		"--watch-runner-dir=":    &cfg.WatchRunnerDir,
	}
}

// setIntEqual parses "--flag=N"; when arg carries prefix it applies the value if it
// passes the [minVal, maxVal] range (maxVal <= 0 means no upper bound) and returns
// true to signal the flag was recognised.
func setIntEqual(arg, prefix string, minVal, maxVal int, apply func(int)) bool {
	if !strings.HasPrefix(arg, prefix) {
		return false
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(arg, prefix)); err == nil && n >= minVal && (maxVal <= 0 || n <= maxVal) {
		apply(n)
	}
	return true
}

// parseEqualFlags handles --flag=value format, dispatching to focused helpers so no
// single function carries the whole option table.
func parseEqualFlags(arg string, cfg *config.Config) {
	for prefix, target := range stringEqualFlags(cfg) {
		if strings.HasPrefix(arg, prefix) {
			*target = strings.TrimPrefix(arg, prefix)
			return
		}
	}
	if parseIntEqualFlags(arg, cfg) || parseMddbEqualFlags(arg, cfg) {
		return
	}
	parseMiscEqualFlags(arg, cfg)
}

// parseIntEqualFlags handles numeric --flag=N options; returns true when recognised.
func parseIntEqualFlags(arg string, cfg *config.Config) bool {
	switch {
	case setIntEqual(arg, "--avif-quality=", 1, 100, func(n int) { cfg.AVIFQuality = n }):
	case setIntEqual(arg, "--webp-quality=", 1, 100, func(n int) { cfg.WebPQuality = n }):
	case setIntEqual(arg, "--max-conns=", 0, 0, func(n int) { cfg.MaxConns = n }):
	case setIntEqual(arg, "--workers=", 0, 0, func(n int) { cfg.BuildWorkers = &n }):
	case setIntEqual(arg, "--cpu-limit=", 0, 0, func(n int) { cfg.Resources.CPU = n }):
	case setIntEqual(arg, "--gc-percent=", -1, 0, func(n int) { cfg.Resources.GCPercent = &n }):
	case setIntEqual(arg, "--paginate=", 0, 0, func(n int) { cfg.Paginate = n }):
	case setIntEqual(arg, "--feed-items=", 1, 0, func(n int) { cfg.FeedItems = n }):
	case setIntEqual(arg, "--toc-depth=", 1, 0, func(n int) { cfg.TOCDepth = n }):
	case strings.HasPrefix(arg, "--port="):
		if port, err := strconv.Atoi(strings.TrimPrefix(arg, "--port=")); err == nil {
			cfg.Port = port
		}
	default:
		return false
	}
	return true
}

// parseMddbEqualFlags handles the --mddb-* options; returns true when recognised.
func parseMddbEqualFlags(arg string, cfg *config.Config) bool {
	switch {
	case setIntEqual(arg, "--mddb-timeout=", 1, 0, func(n int) { cfg.Mddb.Timeout = n }):
	case setIntEqual(arg, "--mddb-batch-size=", 1, 0, func(n int) { cfg.Mddb.BatchSize = n }):
	case setIntEqual(arg, "--mddb-watch-interval=", 1, 0, func(n int) { cfg.Mddb.WatchInterval = n }):
	// --mddb-watch is a boolean toggle handled by parseBoolFlags; a case here was
	// unreachable because only args containing "=" ever get this far (GO-018).
	case strings.HasPrefix(arg, "--mddb-url="):
		cfg.Mddb.URL = strings.TrimPrefix(arg, "--mddb-url=")
		cfg.Mddb.Enabled = true
	case strings.HasPrefix(arg, "--mddb-protocol="):
		if p := strings.TrimPrefix(arg, "--mddb-protocol="); p == "http" || p == "grpc" {
			cfg.Mddb.Protocol = p
		}
	default:
		return false
	}
	return true
}

// parseMiscEqualFlags handles the remaining validated/list --flag=value options.
func parseMiscEqualFlags(arg string, cfg *config.Config) {
	switch {
	case strings.HasPrefix(arg, "--image-sizes="):
		cfg.ImageSizes = parseIntList(strings.TrimPrefix(arg, "--image-sizes="))
	case strings.HasPrefix(arg, "--image-formats="):
		// Preference order, so --image-formats=avif,webp offers AVIF first.
		cfg.ImageFormats = splitContentList(strings.TrimPrefix(arg, "--image-formats="))
	case strings.HasPrefix(arg, "--permalink-post="):
		setPermalink(cfg, "post", strings.TrimPrefix(arg, "--permalink-post="))
	case strings.HasPrefix(arg, "--permalink-page="):
		setPermalink(cfg, "page", strings.TrimPrefix(arg, "--permalink-page="))
	case strings.HasPrefix(arg, "--build-report="): // #338
		cfg.BuildReport = strings.TrimPrefix(arg, "--build-report=")
	case strings.HasPrefix(arg, "--profile="):
		if v := strings.TrimPrefix(arg, "--profile="); v == generator.ProfileText || v == generator.ProfileJSON {
			cfg.Profile = v
		}
	case strings.HasPrefix(arg, "--check-links="):
		if v := strings.TrimPrefix(arg, "--check-links="); v == "warn" || v == "strict" {
			cfg.CheckLinks = v
		}
	case strings.HasPrefix(arg, "--check-images="):
		// strict-decorative additionally reports alt="" (#75).
		if v := strings.TrimPrefix(arg, "--check-images="); v == "warn" || v == "strict" || v == "strict-decorative" {
			cfg.CheckImages = v
		}
	case strings.HasPrefix(arg, "--check-markup="):
		// "" / "off" disable the default warn; strict fails the build (#127).
		if v := strings.TrimPrefix(arg, "--check-markup="); v == "warn" || v == "strict" || v == "off" || v == "" {
			cfg.CheckMarkup = v
		}
	case strings.HasPrefix(arg, "--check-meta="):
		if v := strings.TrimPrefix(arg, "--check-meta="); v == "warn" || v == "strict" {
			cfg.CheckMeta = v
		}
	case strings.HasPrefix(arg, "--check-schema="):
		if v := strings.TrimPrefix(arg, "--check-schema="); v == "warn" || v == "strict" {
			cfg.CheckSchema = v
		}
	case strings.HasPrefix(arg, "--check-acp="):
		if v := strings.TrimPrefix(arg, "--check-acp="); v == "warn" || v == "strict" {
			cfg.CheckACP = v
		}
	case strings.HasPrefix(arg, "--check-consent="):
		if v := strings.TrimPrefix(arg, "--check-consent="); v == "warn" || v == "strict" {
			cfg.CheckConsent = v
		}
	case strings.HasPrefix(arg, "--check-ucp="):
		if v := strings.TrimPrefix(arg, "--check-ucp="); v == "warn" || v == "strict" {
			cfg.CheckUCP = v
		}
	case strings.HasPrefix(arg, "--check-orphans="):
		if v := strings.TrimPrefix(arg, "--check-orphans="); v == "warn" || v == "strict" {
			cfg.CheckOrphans = v
		}
	case strings.HasPrefix(arg, "--check-redirects="):
		if v := strings.TrimPrefix(arg, "--check-redirects="); v == "warn" || v == "strict" {
			cfg.CheckRedirects = v
		}
	// Repeatable: each --content-source adds one root. The CLI form takes the
	// path only; type/category need the config file (CONTENT-002).
	case strings.HasPrefix(arg, "--content-source="):
		if p := strings.TrimSpace(strings.TrimPrefix(arg, "--content-source=")); p != "" {
			cfg.ContentSources = append(cfg.ContentSources, config.ContentSource{Path: p})
		}
	case strings.HasPrefix(arg, "--shortcode-errors="):
		if v := strings.TrimPrefix(arg, "--shortcode-errors="); v == "drop" || v == "keep" || v == "strict" {
			cfg.ShortcodeErrors = v
		}
	case strings.HasPrefix(arg, "--outputs="):
		cfg.Outputs = splitCSV(strings.TrimPrefix(arg, "--outputs="))
	case strings.HasPrefix(arg, "--languages="):
		cfg.Languages = splitCSV(strings.TrimPrefix(arg, "--languages="))
	case strings.HasPrefix(arg, "--page-format="):
		if pf := strings.TrimPrefix(arg, "--page-format="); pf == "directory" || pf == "flat" || pf == "both" {
			cfg.PageFormat = pf
		}
	// Naming the runner's config or directory also selects that runner, so a
	// single flag is enough: --wrangler-dir=booking/apps/api implies --wrangler
	// (GO-054, issue #35).
	case strings.HasPrefix(arg, "--wrangler-config="):
		selectWatchRunner(cfg, "wrangler", "config", strings.TrimPrefix(arg, "--wrangler-config="))
	case strings.HasPrefix(arg, "--workerd-config="):
		selectWatchRunner(cfg, "workerd", "config", strings.TrimPrefix(arg, "--workerd-config="))
	case strings.HasPrefix(arg, "--wrangler-dir="):
		selectWatchRunner(cfg, "wrangler", "dir", strings.TrimPrefix(arg, "--wrangler-dir="))
	case strings.HasPrefix(arg, "--workerd-dir="):
		selectWatchRunner(cfg, "workerd", "dir", strings.TrimPrefix(arg, "--workerd-dir="))
	}
}

// extraEqualValueFlags lists the "--flag=value" options handled outside the
// stringEqualFlags table (the int/mddb/misc dispatchers in parseEqualFlags).
// Together with stringEqualFlags they form the complete set of value-taking
// flags (GO-053). --check-links is absent by design: its bare form is a
// boolean toggle, so only the "=" spelling can carry a mode.
var extraEqualValueFlags = []string{
	"--webp-quality", "--avif-quality", "--image-formats",
	"--max-conns", "--workers", "--cpu-limit", "--gc-percent", "--paginate", "--feed-items", "--toc-depth",
	"--port", "--mddb-timeout", "--mddb-batch-size", "--mddb-watch-interval",
	"--mddb-url", "--mddb-protocol", "--image-sizes", "--permalink-post",
	"--permalink-page", "--outputs", "--languages", "--page-format",
	"--wrangler-config", "--workerd-config", "--wrangler-dir", "--workerd-dir",
	"--shortcode-errors", "--content-source",
}

// valueFlags returns every flag that consumes a value, in bare (no "=") form —
// the single source of truth shared by the space-form parser and the
// positional scanner, so a value like "--deploy cloudflare" is parsed instead
// of leaking into <source>/<template>/<domain> (GO-036, GO-053).
var valueFlags = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{configFlag: true}
	var cfg config.Config
	for prefix := range stringEqualFlags(&cfg) {
		names[strings.TrimSuffix(prefix, "=")] = true
	}
	for _, name := range extraEqualValueFlags {
		names[name] = true
	}
	return names
})

// parseSeparateValueFlags handles the "--flag value" form by delegating to the
// "=" parser, so both spellings share one implementation and every value flag
// accepts both (GO-053). Returns the number of extra args consumed. A known
// value flag with nothing left to consume warns instead of failing silently.
func parseSeparateValueFlags(args []string, i int, cfg *config.Config) int {
	arg := args[i]
	if !valueFlags()[arg] {
		return 0
	}
	if i+1 >= len(args) {
		errf("⚠️  Flag %s expects a value (%s=<value> or %s <value>)\n", arg, arg, arg)
		return 0
	}
	if arg == configFlag {
		return 1 // value already consumed by loadConfig
	}
	parseEqualFlags(arg+"="+args[i+1], cfg)
	return 1
}

// resolveListenAddr computes the dev-server bind address and a user-facing URL.
// SEC-012: it defaults to loopback and flags exposure when an all-interfaces
// address is requested. net.JoinHostPort brackets IPv6 literals so --host=::1
// yields a valid listen address (GO-034).
//
// The URL is plain by default because the preview server is: TLS is opt-in, and
// resolveListenURL is what a caller that has turned it on uses instead of
// rewriting the string afterwards.
func resolveListenAddr(host string, port int) (addr, url string, exposed bool) {
	if host == "" {
		host = "127.0.0.1"
	}
	portStr := strconv.Itoa(port)
	addr = net.JoinHostPort(host, portStr)
	display := host
	if host == "0.0.0.0" || host == "::" {
		display = "127.0.0.1"
		exposed = true
	}
	return addr, resolveListenURL(false, net.JoinHostPort(display, portStr)), exposed
}

// resolveListenURL formats the address a person is meant to open, for the
// scheme the server actually speaks.
func resolveListenURL(secure bool, hostPort string) string {
	scheme := plainScheme
	if secure {
		scheme = plainScheme + "s"
	}
	return (&neturl.URL{Scheme: scheme, Host: hostPort}).String()
}

// The between-builds conversion cache's flags (#270), named so the parser, the
// known-flag list and any future caller all spell them the same way.
const (
	markdownCacheFlag   = "--markdown-cache"
	noMarkdownCacheFlag = "--no-markdown-cache"
)

// plainScheme is the preview server's default. It is not a mistake and not a
// setting a site inherits: this is a development server on loopback, and every
// public deployment is somebody else's TLS.
const plainScheme = "http"

func build(genCfg generator.Config, cfg *config.Config) error {
	warnSnapPrivatePaths(os.Stderr, genCfg, isSnapInstall(executableOf()))
	gen, err := generator.New(genCfg)
	if err != nil {
		return fmt.Errorf("initializing generator: %w", err)
	}
	// The build's own accounting (GO-097). The generator measures its phases;
	// the steps that live out here — images, archives, deployment — join the
	// same report, because a build that spends nine seconds converting images
	// is not explained by anything inside the generator.
	prof := gen.Profile()
	defer emitProfile(prof, cfg)
	defer startPprof(cfg)()
	if err := gen.Generate(); err != nil {
		return fmt.Errorf("generating site: %w", err)
	}
	if err := prof.Measure("Endpoints", func() error { return emitEndpoints(cfg) }); err != nil {
		return err
	}
	runImagesGC(gen, cfg)
	if err := prof.Measure("Images", func() error { return runWebP(cfg, prof) }); err != nil {
		return err
	}
	if err := prof.Measure("Archives", func() error { return runArchives(cfg) }); err != nil {
		return err
	}
	return prof.Measure("Deploy", func() error { return runDeploy(cfg) })
}

// runImagesGC prunes image-cache entries not referenced by this build when
// --images-gc / --images-gc-dry is set (GO-057). Best-effort: a GC failure
// warns without failing the build that just succeeded.
func runImagesGC(gen *generator.Generator, cfg *config.Config) {
	if !cfg.ImagesGC && !cfg.ImagesGCDry {
		return
	}
	dry := cfg.ImagesGCDry
	files, bytes, err := gen.ImagesGC(dry)
	if err != nil {
		errf("⚠️  Image cache GC: %v\n", err)
		return
	}
	if cfg.Quiet {
		return
	}
	verb := "removed"
	if dry {
		verb = "would remove"
	}
	fmt.Printf("   🧹 Image cache GC: %s %d file(s), %d bytes\n", verb, files, bytes)
}

// resolveBuildWorkers turns the configured --workers value into a concrete pool
// size: unset ⇒ one per usable CPU (GOMAXPROCS, which resources.cpu and a
// cgroup CPU limit lower), an explicit 0 (or negative) ⇒ 1 (parallelism off /
// sequential), N ⇒ exactly N (#63… build parallelism).
func resolveBuildWorkers(n *int) int {
	if n == nil {
		return runtime.GOMAXPROCS(0)
	}
	if *n < 1 {
		return 1
	}
	return *n
}

// runWebP converts output images to WebP and rewrites references when --webp is set.
func runWebP(cfg *config.Config, prof *generator.Profile) error {
	if !cfg.WebP && !wantsFormat(cfg, "webp") && !wantsFormat(cfg, "avif") {
		return nil
	}
	// AVIF first: it encodes from the originals, and the WebP pass below
	// replaces them in place unless webp_keep_original is set (#178).
	runAVIF(cfg)
	opts := webp.ConvertOptions{
		Quality:      cfg.WebPQuality,
		Quiet:        cfg.Quiet,
		Force:        cfg.ReconvertImages,
		Sizes:        cfg.ImageSizes,
		KeepOriginal: cfg.WebPKeepOriginal,
		Workers:      buildWorkers(cfg),
		SkipDirs:     ogCardSkipDirs(cfg.OGCards),
		Origin:       siteOrigin(cfg.Domain),
	}
	converted, saved, err := webp.ConvertDirectory(cfg.OutputDir, opts)
	if err != nil {
		return fmt.Errorf("converting to WebP: %w", err)
	}
	// The site's own absolute image URLs (og:image, #350) are rewritten too,
	// except share cards whose original is kept (#385).
	if err := webp.UpdateReferencesOnSite(cfg.OutputDir, siteOrigin(cfg.Domain), cfg.WebPKeepOriginal); err != nil {
		return fmt.Errorf("updating image references: %w", err)
	}
	// Emit responsive srcset/sizes for images that have variants (ASSET-004).
	if err := webp.EmitSrcset(cfg.OutputDir, cfg.ImageSizes, cfg.ImageSizesAttr); err != nil {
		return fmt.Errorf("emitting responsive srcset: %w", err)
	}
	prof.Count("images converted", int64(converted))
	prof.Count("image bytes saved", saved)
	if !cfg.Quiet && converted > 0 {
		fmt.Printf("   📊 Converted %d images, saved %.1f MB\n", converted, float64(saved)/(1024*1024))
	}
	// The <picture> wrap comes last: it needs the <img src=".webp"> that
	// UpdateReferences and EmitSrcset have just produced.
	if wantsFormat(cfg, "avif") && webp.AVIFAvailable() {
		if err := webp.EmitPicture(cfg.OutputDir); err != nil {
			return fmt.Errorf("offering AVIF via <picture>: %w", err)
		}
	}
	return nil
}

// wantsFormat reports whether image_formats names a format.
// pendingImageFormats are the formats runWebP will write after the build.
func pendingImageFormats(cfg *config.Config) []string {
	var out []string
	if cfg.WebP || wantsFormat(cfg, "webp") {
		out = append(out, "webp")
	}
	if wantsFormat(cfg, "avif") {
		out = append(out, "avif")
	}
	return out
}

func wantsFormat(cfg *config.Config, name string) bool {
	for _, f := range cfg.ImageFormats {
		if strings.EqualFold(strings.TrimSpace(f), name) {
			return true
		}
	}
	return false
}

// runAVIF emits the site-level AVIF derivatives and offers them via <picture>
// (#178). A no-op unless image_formats asks for avif.
//
// A missing encoder is a warning rather than a failure: the site still has its
// WebP and its originals, and stopping a build over an optional tool would make
// the format unusable on exactly the machines most likely to lack it.
func runAVIF(cfg *config.Config) {
	if !wantsFormat(cfg, "avif") {
		return
	}
	made, err := webp.ConvertDirectoryAVIF(cfg.OutputDir, webp.AVIFOptions{
		Quality:  cfg.AVIFQuality,
		Sizes:    cfg.ImageSizes,
		Force:    cfg.ReconvertImages,
		Quiet:    cfg.Quiet,
		Workers:  buildWorkers(cfg),
		SkipDirs: ogCardSkipDirs(cfg.OGCards),
	})
	// The pass fails only when avifenc is not installed (one encoder failing
	// skips that image), and that costs the site its AVIF copies, not the build.
	if err != nil {
		if !cfg.Quiet {
			fmt.Println("   ⚠️  image_formats lists avif but avifenc is not installed — skipping it.")
			fmt.Println("      Debian/Ubuntu: apt install libavif-bin · Alpine: apk add libavif-apps · macOS: brew install libavif")
			fmt.Println("      The site still publishes WebP and the originals.")
		}
		return
	}
	if !cfg.Quiet && made > 0 {
		fmt.Println(webp.AVIFSummary(made))
	}
}

// runArchives creates the requested deployment archives (ZIP, tar.gz, tar.xz).
func runArchives(cfg *config.Config) error {
	if cfg.Zip {
		if err := createZipArchive(cfg); err != nil {
			return err
		}
	}
	if cfg.TarGz {
		if err := makeArchive(cfg, "tar.gz", createTarGz); err != nil {
			return err
		}
	}
	if cfg.TarXz {
		if err := makeArchive(cfg, "tar.xz", createTarXz); err != nil {
			return err
		}
	}
	return nil
}

// createZipArchive builds <domain>.zip and reports its size (warning past 25 MB).
func createZipArchive(cfg *config.Config) error {
	zipFileName := fmt.Sprintf("%s.zip", cfg.Domain)
	if err := createZip(cfg.OutputDir, zipFileName); err != nil {
		return fmt.Errorf("creating ZIP: %w", err)
	}
	if cfg.Quiet {
		return nil
	}
	info, err := os.Stat(zipFileName) // #nosec G703 -- CLI tool checks its own output
	if err != nil {
		return nil
	}
	sizeMB := float64(info.Size()) / (1024 * 1024)
	fmt.Printf("📦 Created deployment package: %s (%.1f MB)\n", zipFileName, sizeMB)
	if sizeMB > 25 {
		fmt.Printf("⚠️  Warning: File exceeds Cloudflare Pages 25MB limit!\n")
	}
	return nil
}

// runDeploy publishes the output tree to the configured provider (v1.8.1). No-op when
// --deploy is unset.
func runDeploy(cfg *config.Config) error {
	if cfg.Deploy == "" {
		return nil
	}
	url, err := deploy.Run(context.Background(), deploy.Options{
		Provider: cfg.Deploy,
		Dir:      cfg.OutputDir,
		Project:  cfg.DeployProject,
		Branch:   cfg.DeployBranch,
		Target:   cfg.DeployTarget,
		Quiet:    cfg.Quiet,
	})
	if err != nil {
		return fmt.Errorf("deploy to %s: %w", cfg.Deploy, err)
	}
	if !cfg.Quiet && url != "" {
		fmt.Printf("🚀 Deployed to %s\n", url)
	}
	return nil
}

// makeArchive builds a <domain>.<ext> archive from the output directory and reports
// its size (v1.8.1).
func makeArchive(cfg *config.Config, ext string, fn func(src, out string) error) error {
	name := fmt.Sprintf("%s.%s", cfg.Domain, ext)
	if err := fn(cfg.OutputDir, name); err != nil {
		return fmt.Errorf("creating %s: %w", ext, err)
	}
	if !cfg.Quiet {
		if info, err := os.Stat(name); err == nil { // #nosec G703 -- CLI checks its own output
			fmt.Printf("📦 Created deployment package: %s (%.1f MB)\n", name, float64(info.Size())/(1024*1024))
		}
	}
	return nil
}

func hasChanges(dirs []string, lastBuild time.Time) bool {
	changed := false
	for _, dir := range dirs {
		_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error { // #nosec G703 -- CLI tool scans user's content dirs
			if err != nil {
				return nil
			}
			if !info.IsDir() {
				if info.ModTime().After(lastBuild) {
					changed = true
					return io.EOF
				}
			}
			return nil
		})
		if changed {
			break
		}
	}
	return changed
}

// createZip builds a ZIP archive of sourceDir at zipFileName. Errors from the
// writer Close (which emits the ZIP central directory) and from the file Close
// are propagated so a corrupt archive is never reported as success (GO-024).
func createZip(sourceDir, zipFileName string) error {
	zipFile, err := os.Create(zipFileName) // #nosec G304,G703 -- CLI tool creates user's output file
	if err != nil {
		return fmt.Errorf("creating zip file: %w", err)
	}
	if err := writeZip(sourceDir, zipFile); err != nil {
		_ = zipFile.Close()
		return err
	}
	return closeZipFile(zipFile)
}

// closeZipFile closes the finished archive and reports a failure. On a local
// disk Close almost never fails; on NFS or past a quota it is where a deferred
// write error finally surfaces, and the archive is then incomplete (GO-024).
func closeZipFile(f io.Closer) error {
	if err := f.Close(); err != nil {
		return fmt.Errorf("closing zip file: %w", err)
	}
	return nil
}

// writeZip streams every entry under sourceDir into a ZIP archive written to w.
// The central directory is written by zip.Writer.Close, so its error must be
// returned — swallowing it would deploy a truncated archive with exit code 0
// (GO-024).
func writeZip(sourceDir string, w io.Writer) error {
	zipWriter := zip.NewWriter(w)

	err := filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error { // #nosec G703 -- CLI tool walks user's output dir
		if err != nil {
			return err
		}
		if path == sourceDir {
			return nil
		}
		return zipAddEntry(zipWriter, sourceDir, path, info)
	})
	if err != nil {
		_ = zipWriter.Close()
		return fmt.Errorf("walking directory: %w", err)
	}
	if err := zipWriter.Close(); err != nil {
		return fmt.Errorf("finalizing zip: %w", err)
	}
	return nil
}

// zipAddEntry writes one file or directory entry (relative to sourceDir) into zw.
func zipAddEntry(zw *zip.Writer, sourceDir, path string, info os.FileInfo) error {
	relPath, err := filepath.Rel(sourceDir, path)
	if err != nil {
		return fmt.Errorf("getting relative path: %w", err)
	}
	relPath = strings.ReplaceAll(relPath, string(os.PathSeparator), "/")

	// zip.FileInfoHeader has never returned a non-nil error (it only fills
	// fields from info), so there is no failure to handle here.
	header, _ := zip.FileInfoHeader(info)
	header.Name = relPath

	if info.IsDir() {
		header.Name += "/"
		_, err = zw.CreateHeader(header)
		return err
	}

	header.Method = zip.Deflate

	writer, err := zw.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("creating zip entry: %w", err)
	}

	file, err := os.Open(path) // #nosec G304,G122 -- CLI tool reads user's output files
	if err != nil {
		return fmt.Errorf("opening file: %w", err)
	}
	defer func() { _ = file.Close() }()

	_, err = io.Copy(writer, file)
	return err
}

func printUsage() {
	fmt.Println("SSG - Static Site Generator")
	fmt.Printf("Version %s · %s\n", Version, licenseLine())
	fmt.Println("")
	fmt.Println("Usage: ssg <source> <template> <domain> [options]")
	fmt.Println("       ssg --config .ssg.yaml")
	fmt.Println("       ssg --mddb-url=http://localhost:8080 --mddb-collection=blog <template> <domain>")
	fmt.Println("")
	fmt.Println("Arguments:")
	fmt.Println("  source    - Content source folder name (inside content-dir)")
	fmt.Println("  template  - Template name (inside templates-dir)")
	fmt.Println("  domain    - Target domain for the generated site")
	fmt.Println("")
	fmt.Println("Subcommands:")
	fmt.Println("  ssg init [name]        - Scaffold a new site")
	fmt.Println("  ssg new worker <kind>  - Scaffold a Pages Functions worker")
	fmt.Println("  ssg new wrangler       - Generate a starter wrangler.toml")
	fmt.Println("  ssg graph [path]       - What a change rebuilds, and why a build cannot be narrowed")
	fmt.Println("  ssg config view|set|unset - Read and edit the config, comments intact")
	fmt.Println("  ssg config schema      - Every config key as JSON: type, default, description, class")
	fmt.Println("  ssg profile page /url/ - What one page cost in the last profiled build")
	fmt.Println("  ssg import redirects   - Convert a Next.js redirects() rule set")
	fmt.Println("  ssg migrate <src> <url> - Migrate a live site (see 'ssg migrate --help')")
	fmt.Println("  ssg repair [--fix]     - Find (and fix) markup a migration left indented")
	fmt.Println("  ssg mcp                - Development MCP server for AI-assisted editing")
	fmt.Println("                           (designer + content manager; see 'ssg mcp --help')")
	fmt.Println("")
	fmt.Println("Configuration:")
	fmt.Println("  --config=FILE          - Load config from YAML/TOML/JSON file")
	fmt.Println("                           Auto-detects: .ssg.yaml, .ssg.toml, .ssg.json")
	fmt.Println("  --domain=HOST          - Build for HOST instead of `domain:` or the <domain>")
	fmt.Println("                           argument (e.g. --domain=staging.example.com)")
	fmt.Println("                           `domain:` may also be ${NAME} from the environment")
	fmt.Println("")
	fmt.Println("Template Engine:")
	fmt.Println("  --engine=ENGINE        - Template engine (default: go)")
	fmt.Println("                           Supported: go, pongo2, mustache, handlebars")
	fmt.Println("                           (alt engines load the theme's own templates verbatim)")
	fmt.Println("  --online-theme=URL     - Download theme from URL (GitHub, GitLab, or direct ZIP)")
	fmt.Println("                           Example: --online-theme=https://github.com/user/hugo-theme")
	fmt.Println("                           Pin a tag/branch/commit: --online-theme=https://github.com/user/theme@v1.2.0")
	fmt.Println("  --online-theme-sha256=HEX - Expected SHA-256 of the theme archive; a mismatch stops the build")
	fmt.Println("")
	fmt.Println("MDDB Content Source (https://github.com/tradik/mddb):")
	fmt.Println("  --mddb-url=URL         - MDDB server URL (enables mddb mode)")
	fmt.Println("                           HTTP: http://localhost:11023")
	fmt.Println("                           gRPC: localhost:11024")
	fmt.Println("  --mddb-protocol=PROTO  - Connection protocol: http (default) or grpc")
	fmt.Println("  --mddb-collection=NAME - Collection name for pages/posts")
	fmt.Println("  --mddb-key=KEY         - API key for authentication (optional)")
	fmt.Println("  --mddb-lang=LANG       - Language filter (e.g., en_US, pl_PL)")
	fmt.Println("  --mddb-timeout=SEC     - Request timeout in seconds (default: 30)")
	fmt.Println("  --mddb-batch-size=N    - Batch size for pagination (default: 1000)")
	fmt.Println("  --mddb-watch           - Watch MDDB for changes and rebuild automatically")
	fmt.Println("  --mddb-watch-interval=SEC - Watch interval in seconds (default: 30)")
	fmt.Println("  --mddb-trusted         - Trust MDDB content: skip the HTML sanitizer MDDB builds get by default")
	fmt.Println("")
	fmt.Println("Server & Development:")
	fmt.Println("  --http                 - Start built-in HTTP server (also serves configured endpoints:)")
	fmt.Println("  --host=ADDR            - Dev server bind address (default: 127.0.0.1; use 0.0.0.0 to expose)")
	fmt.Println("  --port=PORT            - HTTP server port (default: 8888)")
	fmt.Println("  --watch                - Watch for changes and rebuild automatically")
	fmt.Println("  --clean                - Clean output directory before build")
	fmt.Println("")
	fmt.Println("Watch runners (spawned alongside --watch):")
	fmt.Println("  --wrangler                  - Run `npx wrangler dev` in the background")
	fmt.Println("  --workerd                   - Run `workerd serve` in the background")
	fmt.Println("  --watch-runner=CMD          - Run a custom command in the background")
	fmt.Println("  --wrangler-config=FILE      - wrangler config outside the project (implies --wrangler)")
	fmt.Println("  --workerd-config=FILE       - workerd config outside the project (implies --workerd)")
	fmt.Println("  --wrangler-dir=DIR          - Run wrangler in DIR, e.g. a monorepo's Worker dir")
	fmt.Println("  --workerd-dir=DIR           - Run workerd in DIR")
	fmt.Println("  --watch-runner-config=FILE  - Runner-agnostic form of the *-config flags")
	fmt.Println("  --watch-runner-dir=DIR      - Runner-agnostic form of the *-dir flags")
	fmt.Println("")
	fmt.Println("Public Server Hardening (TLS/HTTP2/HTTP3, opt-in):")
	fmt.Println("  --tls-cert=FILE        - TLS certificate (PEM); with --tls-key enables HTTPS + HTTP/2")
	fmt.Println("  --tls-key=FILE         - TLS private key (PEM), paired with --tls-cert")
	fmt.Println("  --tls-auto             - Automatic Let's Encrypt certificates (needs --tls-domain, port 443)")
	fmt.Println("  --tls-domain=HOST      - Domain(s) for autocert (comma-separated)")
	fmt.Println("  --http3                - Advertise & serve HTTP/3 (QUIC) alongside HTTP/2 (requires TLS)")
	fmt.Println("  --gzip                 - gzip-compress responses when the client accepts it")
	fmt.Println("  --max-conns=N          - Cap simultaneous connections (0 = unlimited)")
	fmt.Println("  --workers=N            - Parallel build workers (default: one per CPU; 0 = off/sequential)")
	fmt.Println("  --mem-limit=SIZE       - Soft memory limit for the process, e.g. 512MiB, 1GiB, or none (default: 90% of a cgroup limit)")
	fmt.Println("  --cpu-limit=N          - Use at most N CPUs; also caps --workers")
	fmt.Println("  --gc-percent=N         - GC heap headroom (Go default 100; lower = smaller heap, more GC work)")
	fmt.Println("")
	fmt.Println("Output Control:")
	fmt.Println("  --sitemap-off          - Disable sitemap.xml generation")
	fmt.Println("  --robots-off           - Disable robots.txt generation")
	fmt.Println("  --not-found-off        - Disable the generated 404.html (a page slugged")
	fmt.Println("                           \"404\" still wins; without either, static hosts")
	fmt.Println("                           answer unknown paths with index.html and a 200)")
	fmt.Println("  --pretty-html          - Prettify HTML (remove blank lines; <pre>/<textarea> kept as written)")
	fmt.Println("  --relative-links       - Convert absolute URLs to relative links")
	fmt.Println("  --post-url-format=FMT  - Post URL format: 'date' (default: /YYYY/MM/DD/slug/)")
	fmt.Println("                           or 'slug' (/slug/ using slug or link field)")
	fmt.Println("  --page-format=FMT      - Page output format:")
	fmt.Println("                           'directory' (default: slug/index.html)")
	fmt.Println("                           'flat' (slug.html)")
	fmt.Println("                           'both' (slug/index.html AND slug.html)")
	fmt.Println("  --minify-all           - Minify HTML, CSS, and JS")
	fmt.Println("  --minify-html          - Minify HTML output")
	fmt.Println("  --minify-css           - Minify CSS output")
	fmt.Println("  --minify-js            - Minify JS output")
	fmt.Println("  --sourcemap            - Emit v3 source maps (*.js.map/*.css.map) for minified JS/CSS")
	fmt.Println("  --fingerprint          - Content-hash CSS/JS names + manifest for immutable caching")
	fmt.Println("  --scss                 - Compile *.scss via dart-sass before bundling/minify (optional tool)")
	fmt.Println("  --sass-binary=PATH     - Explicit dart-sass binary (default: `sass` from PATH)")
	fmt.Println("  --lastmod-from-git     - Derive sitemap <lastmod> from each file's last git commit")
	fmt.Println("  --permalink-post=PAT   - Post URL pattern, tokens :year :month :day :slug :category")
	fmt.Println("  --permalink-page=PAT   - Page URL pattern (same tokens)")
	fmt.Println("")
	fmt.Println("Authoring:")
	fmt.Println("  --math                 - Render math: inject KaTeX on pages with $$…$$ or fenced ```math blocks")
	fmt.Println("  --highlight            - Syntax-highlight fenced code blocks (Chroma)")
	fmt.Println("  --highlight-style=NAME - Chroma style for --highlight (default: github)")
	fmt.Println("  --toc                  - Insert a table of contents on pages that opt in")
	fmt.Println("  --toc-depth=N          - Max heading depth for the TOC (default: 3)")
	fmt.Println("  --sanitize-html        - Sanitize raw HTML in markdown via bluemonday UGC policy (FE-005)")
	fmt.Println("  --seo                  - Inject OpenGraph/Twitter/JSON-LD into pages lacking their own")
	fmt.Println("                           (opt-in since v1.8.2; --seo-off / seo_off forces it off, deprecated)")
	fmt.Println("  --timezone=ZONE        - IANA zone for content dates in permalinks/templates (e.g. Europe/Warsaw);")
	fmt.Println("                           per-language overrides via language_timezones: in .ssg.yaml")
	fmt.Println("")
	fmt.Println("Feeds, Search & Listings:")
	fmt.Println("  --feed                 - Generate an Atom feed (feed.xml)")
	fmt.Println("                           (feeds: in config adds more, in atom | rss | json)")
	fmt.Println("  --feed-items=N         - Max entries in the feed (default: 20)")
	fmt.Println("  --search-index         - Emit search-index.json for client-side search")
	fmt.Println("  --webmcp               - Declare the site's tools to a browser agent (WebMCP)")
	fmt.Println("  --paginate=N           - Posts per index page; 0 disables pagination (default)")
	fmt.Println("  --outputs=LIST         - Extra output formats per page, comma-separated (e.g. json)")
	fmt.Println("  --check-links          - Validate internal links after build (warn mode)")
	fmt.Println("  --check-links=MODE     - warn | strict (strict fails the build on dead links)")
	fmt.Println("  --check-images         - Report images with no alt attribute (warn mode)")
	fmt.Println("  --check-images=MODE    - warn | strict | strict-decorative (also reports alt=\"\")")
	fmt.Println("  --check-meta           - Validate title/description on indexable pages (warn mode)")
	fmt.Println("  --check-meta=MODE      - warn | strict (strict fails the build)")
	fmt.Println("  --check-markup=MODE    - warn (default) | strict | off — report source markup")
	fmt.Println("                           indented into a code block ('ssg repair --fix')")
	fmt.Println("  --no-check-markup      - Turn that default check off")
	fmt.Println("  --check-schema         - Validate emitted JSON-LD against required properties (warn)")
	fmt.Println("  --check-schema=MODE    - warn | strict (strict fails the build)")
	fmt.Println("  --check-acp            - Validate the rows of format: acp feeds (warn mode)")
	fmt.Println("  --check-acp=MODE       - warn | strict (strict fails the build)")
	fmt.Println("  --check-ucp            - Validate the UCP attributes of google-merchant feeds (warn mode)")
	fmt.Println("  --check-ucp=MODE       - warn | strict (strict fails the build)")
	fmt.Println("  --check-consent        - Report third-party scripts/iframes without data-consent-category (warn)")
	fmt.Println("  --check-consent=MODE   - warn | strict (strict fails the build)")
	fmt.Println("  --check-orphans        - Report indexable pages with no inbound links (warn mode)")
	fmt.Println("  --check-orphans=MODE   - warn | strict (strict fails the build)")
	fmt.Println("  --check-redirects      - Report links the host would redirect (needs pretty_urls)")
	fmt.Println("  --check-redirects=MODE - warn | strict (strict fails the build)")
	fmt.Println("  --auto-excerpt         - Derive a missing excerpt from the opening paragraph")
	fmt.Println("  --shortcode-errors=M   - drop (default) | keep | strict — what a shortcode that")
	fmt.Println("                           fails to render leaves in the page (keep = its raw source,")
	fmt.Println("                           strict = keep and fail the build)")
	fmt.Println("  --strict               - Escalate every soft build problem into a hard failure")
	fmt.Println("  --route-manifest       - Write routes.json so the route contract ships with the site")
	fmt.Println("  --build-report[=FILE]  - Write a JSON build report (version, duration, pages) to FILE, default build.json")
	fmt.Println("  --edit                 - Turn the preview into an editor (needs --http --watch); see docs/EDITING.md")
	fmt.Println("  --incremental          - Rebuild only what a change affects (default in --watch)")
	fmt.Println("  --markdown-cache       - Keep converted Markdown between builds (off by default; see docs)")
	fmt.Println("  --profile[=json]       - Report where the build's time went; json writes build-profile.json")
	fmt.Println("  --profile-pprof=DIR    - Also write cpu.prof and heap.prof for `go tool pprof`")
	fmt.Println("  --notify               - Announce new and changed posts to the configured channels")
	fmt.Println("")
	fmt.Println("Internationalisation (docs/I18N.md):")
	fmt.Println("  --languages=LIST       - Build languages, comma-separated (e.g. en,pl)")
	fmt.Println("  --default-language=LC  - Default (unprefixed) language (default: first of --languages)")
	fmt.Println("")
	fmt.Println("Image Processing:")
	fmt.Println("  --webp                 - Convert images to WebP format (requires cwebp)")
	fmt.Println("  --webp-quality=N       - WebP compression quality 1-100 (default: 60)")
	fmt.Println("  --image-formats=a,b    - Publish images in these formats, best first")
	fmt.Println("                           (e.g. avif,webp). AVIF needs the optional avifenc;")
	fmt.Println("                           a missing encoder is skipped with a warning.")
	fmt.Println("  --avif-quality=N       - AVIF quality 1-100 (default: 45)")
	fmt.Println("  --webp-keep-original   - Keep originals next to .webp files (safe for themes")
	fmt.Println("                           with hardcoded .png/.jpg refs); default replaces them")
	fmt.Println("  --reconvert-images     - Force reconvert even if WebP already exists")
	fmt.Println("  --image-sizes=A,B,C    - Responsive widths (px) → WebP variants + srcset (e.g. 480,960,1600)")
	fmt.Println("  --image-sizes-attr=VAL - Value of the generated sizes attribute (default: 100vw)")
	fmt.Println("  --images-gc            - After the build, delete image-cache entries it no longer references")
	fmt.Println("  --images-gc-dry        - Report what --images-gc would delete, without deleting")
	fmt.Println("")
	fmt.Println("Deployment:")
	fmt.Println("  --zip                  - Create ZIP archive of the output tree")
	fmt.Println("  --targz                - Create gzip-compressed tarball (.tar.gz) of the output tree")
	fmt.Println("  --tarxz                - Create xz-compressed tarball (.tar.xz) of the output tree")
	fmt.Println("")
	fmt.Println("Publish (native deploy — credentials/secrets come from the environment):")
	fmt.Println("  --deploy=PROVIDER      - cloudflare | github-pages | netlify | vercel | ftp | sftp")
	fmt.Println("  --deploy-project=NAME  - Pages/site/project name (cloudflare, netlify, vercel)")
	fmt.Println("  --deploy-branch=BRANCH - Target branch (cloudflare, github-pages; default gh-pages)")
	fmt.Println("  --deploy-target=URL    - ftp://user@host/path, sftp://user@host/path, or a git remote")
	fmt.Println("    cloudflare  → CLOUDFLARE_API_TOKEN, CLOUDFLARE_ACCOUNT_ID")
	fmt.Println("    github-pages→ GITHUB_TOKEN (https remotes) or an SSH key")
	fmt.Println("    netlify     → NETLIFY_AUTH_TOKEN (+ site via --deploy-project/NETLIFY_SITE_ID)")
	fmt.Println("    vercel      → VERCEL_TOKEN, VERCEL_ORG_ID (+ project via --deploy-project)")
	fmt.Println("    ftp         → FTP_USERNAME, FTP_PASSWORD")
	fmt.Println("    sftp        → SSH_USERNAME, SSH_PASSWORD or SSH_KEY_FILE (host in known_hosts)")
	fmt.Println("")
	fmt.Println("Paths:")
	fmt.Println("  --content-dir=PATH     - Content directory (default: content)")
	fmt.Println("  --templates-dir=PATH   - Templates directory (default: templates)")
	fmt.Println("  --output-dir=PATH      - Output directory (default: output)")
	fmt.Println("  --static-dir=PATH      - Static passthrough directory copied verbatim to output (default: static)")
	fmt.Println("  --data-dir=PATH        - Data files dir (*.yaml|*.json) exposed as .Data.* (default: data)")
	fmt.Println("  --content-source=DIR   - Extra Markdown root merged into the site; repeatable.")
	fmt.Println("                           With one or more, <source> becomes optional. Per-source")
	fmt.Println("                           type/category need content_sources: in the config file.")
	fmt.Println("")
	fmt.Println("External sources (docs/EXTERNAL_SOURCES.md):")
	fmt.Println("  --offline                    - Serve external sources from the disk cache only")
	fmt.Println("  --refresh-external-sources   - Force re-fetch, ignoring fresh cache entries")
	fmt.Println("  --clear-external-cache       - Wipe the external-source disk cache before the build")
	fmt.Println("  --external-source=NAME       - Narrow --refresh-external-sources to one source")
	fmt.Println("")
	fmt.Println("Other:")
	fmt.Println("  --quiet, -q            - Suppress output (only exit codes)")
	fmt.Println("  --version, -v          - Show version")
	fmt.Println("  --license              - Show the license and what it allows")
	fmt.Println("  --help, -h             - Show this help")
	fmt.Println("")
	fmt.Println("Every value flag accepts both --flag=value and --flag value (GO-053).")
	fmt.Println("Single-dash aliases exist for a few toggles: -zip -webp -watch -http (and --pretty for --pretty-html).")
	fmt.Println("")
	fmt.Println("Examples:")
	fmt.Println("  ssg my-site simple example.com --http --watch")
	fmt.Println("  ssg my-site krowy example.com --clean --minify-all --zip --targz --tarxz")
	fmt.Println("  ssg my-site simple example.com --http --port=443 --tls-cert=cert.pem --tls-key=key.pem --http3 --gzip")
	fmt.Println("  ssg my-site simple example.com --http --port=443 --tls-auto --tls-domain=example.com --max-conns=1024 --mem-limit=512MiB")
	fmt.Println("  ssg my-site mytheme example.com --engine=go")
	fmt.Println("  ssg my-site themename example.com --online-theme=https://github.com/user/hugo-theme")
	fmt.Println("  ssg --config .ssg.yaml --http --watch")
	fmt.Println("")
	fmt.Println("MDDB Examples:")
	fmt.Println("  # Fetch content from MDDB server (HTTP)")
	fmt.Println("  ssg --mddb-url=http://localhost:11023 --mddb-collection=blog krowy example.com")
	fmt.Println("")
	fmt.Println("  # Use gRPC connection (faster)")
	fmt.Println("  ssg --mddb-url=localhost:11024 --mddb-protocol=grpc --mddb-collection=blog krowy example.com")
	fmt.Println("")
	fmt.Println("  # With language filter and API key")
	fmt.Println("  ssg --mddb-url=https://mddb.example.com --mddb-collection=site \\")
	fmt.Println("      --mddb-lang=en_US --mddb-key=secret krowy example.com")
}

// watchRunnerCommand resolves a runner name (or a full custom command line) plus
// an optional config-file path into the program and arguments to execute.
// runnerConfig lets the runner's own config live anywhere on disk instead of
// next to the project: wrangler and custom commands take `--config <path>`,
// workerd takes the config as its positional argument (GO-054).
// Returns an empty name when the runner is blank.
func watchRunnerCommand(runner, runnerConfig string) (string, []string) {
	switch runner {
	case "wrangler":
		args := []string{"wrangler", "dev"}
		if runnerConfig != "" {
			args = append(args, "--config", runnerConfig)
		}
		return "npx", args
	case "workerd":
		args := []string{"serve"}
		if runnerConfig != "" {
			args = append(args, runnerConfig)
		}
		return "workerd", args
	default:
		parts := strings.Fields(runner)
		if len(parts) == 0 {
			return "", nil
		}
		args := parts[1:]
		if runnerConfig != "" {
			args = append(args, "--config", runnerConfig)
		}
		return parts[0], args
	}
}

// runnerMissingMessage explains a runner that is not installed (#326): the
// static preview keeps working, the Functions do not, and the reader is told
// how to get them or how to stop being told. In the Docker image there is no
// Node at all, which is worth saying in so many words.
func runnerMissingMessage(cmdName, runner string, inDocker bool) string {
	msg := fmt.Sprintf("ℹ️  Watch runner %q not started: %s is not installed here, so /api/* Functions are not served "+
		"(the static preview works).\n", runner, cmdName)
	if inDocker {
		msg += "   The ssg Docker image has no Node: run `npx wrangler pages dev output` on the host beside it, " +
			"or use an image with Node.\n"
	} else {
		msg += "   Install Node.js (for npx and wrangler), or run the runner yourself.\n"
	}
	return msg + "   Set watch_runner: none to preview without Functions and skip this note (docs/WORKERS.md).\n"
}

// watchRunnerSpec describes the background process to spawn: which runner, the
// config file it should read, and the directory it runs in. Dir covers the
// monorepo layout where the Worker sits in a subdirectory while content and
// templates stay at the repo root (GO-054).
type watchRunnerSpec struct {
	Runner string
	Config string
	Dir    string
	Quiet  bool
}

// resolveRunnerConfig makes a config path absolute when the runner starts in
// another directory, so the path stays relative to where ssg was invoked rather
// than silently re-anchoring to the runner's Dir. Missing files only warn: the
// runner's own error message is more precise than anything guessed here.
func resolveRunnerConfig(spec watchRunnerSpec) string {
	path := spec.Config
	if path == "" {
		return ""
	}
	if spec.Dir != "" && !filepath.IsAbs(path) {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	if _, err := os.Stat(path); err != nil {
		errf("⚠️  Watch-runner config %q not found: %v\n", path, err)
	}
	return path
}

// startWatchRunner spawns a background watch runner process (e.g. wrangler,
// workerd, or a custom command) per spec.
func startWatchRunner(spec watchRunnerSpec) *exec.Cmd {
	runnerConfig := resolveRunnerConfig(spec)

	cmdName, cmdArgs := watchRunnerCommand(spec.Runner, runnerConfig)
	if cmdName == "" {
		return nil
	}
	if spec.Dir != "" {
		if _, err := os.Stat(spec.Dir); err != nil {
			errf("⚠️  Watch-runner directory %q not usable: %v\n", spec.Dir, err)
			return nil
		}
	}
	if _, err := exec.LookPath(cmdName); err != nil {
		errf("%s", runnerMissingMessage(cmdName, spec.Runner, isDockerInstall()))
		return nil
	}
	if !spec.Quiet {
		where := ""
		if spec.Dir != "" {
			where = fmt.Sprintf(" (in %s)", spec.Dir)
		}
		fmt.Printf("⚡ Starting watch runner%s: %s %s...\n", where, cmdName, strings.Join(cmdArgs, " "))
	}

	// #nosec G204 -- the runner command, its config path and its directory come
	// from this user's own --watch-runner/--*-config/--*-dir flags or config file;
	// running them is the feature
	cmd := exec.Command(cmdName, cmdArgs...)
	cmd.Dir = spec.Dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		errf("⚠️  Failed to start watch runner %q: %v\n", spec.Runner, err)
		return nil
	}

	// Clean up child process on exit signals
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigs
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		os.Exit(0)
	}()

	return cmd
}

// warnUnknownFlags names an option ssg does not accept instead of ignoring it
// (#152). `--output=public` reads like it should work — the config key is
// `output_dir` and the flag is `--output-dir` — and the build then wrote to
// output/ and said nothing, which looks like the flag was honoured and the
// site was built somewhere else.
//
// It warns rather than fails: a script that passes an option a future ssg will
// understand keeps working, and the operator still sees the line.
func warnUnknownFlags(args []string, cfg *config.Config) {
	known := knownFlagNames(cfg)
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") || arg == "-" || arg == "--" {
			continue
		}
		name := arg
		if i := strings.Index(name, "="); i >= 0 {
			name = name[:i]
		}
		if known[name] {
			continue
		}
		msg := fmt.Sprintf("⚠️  Unknown option %s — ignored", name)
		if near := nearestFlag(name, known); near != "" {
			msg += fmt.Sprintf(" (did you mean %s?)", near)
		}
		errln(msg + "; run `ssg --help` for the list")
	}
}

// knownFlagNames is every option the parsers accept, gathered from the same
// tables they read, so a new flag cannot be added without this knowing it.
func knownFlagNames(cfg *config.Config) map[string]bool {
	names := map[string]bool{}
	for name := range valueFlags() {
		names[name] = true
	}
	for prefix := range stringEqualFlags(cfg) {
		names[strings.TrimSuffix(prefix, "=")] = true
	}
	for _, name := range boolFlagNames(cfg) {
		names[name] = true
	}
	for _, name := range standaloneFlagNames {
		names[name] = true
	}
	return names
}

// standaloneFlagNames are the options handled outside the tables: the ones with
// their own branch in parseBoolFlags/parseSpecialFlags.
var standaloneFlagNames = []string{
	"--help", "-h", "--version", "-v", "--license", "--auto-reload", "--no-auto-reload",
	markdownCacheFlag, noMarkdownCacheFlag,
	"--profile", "--build-report",
	"--check-links", "--check-images", "--check-meta", "--check-schema", "--check-acp",
	"--check-ucp", "--check-consent", "--check-orphans", "--check-redirects", "--check-markup", "--seo-off", "--no-check-markup",
}

// nearestFlag returns the known option closest to what was typed, so a
// near-miss points at the right one instead of at the whole help text. Only a
// clear neighbour qualifies: a prefix match, or one edit away.
func nearestFlag(typed string, known map[string]bool) string {
	best, bestScore := "", 0
	for name := range known {
		score := 0
		switch {
		case strings.HasPrefix(name, typed):
			score = 3
		case strings.HasPrefix(typed, name):
			score = 2
		case editDistanceAtMostOne(typed, name):
			score = 1
		}
		if score > bestScore || (score == bestScore && score > 0 && name < best) {
			best, bestScore = name, score
		}
	}
	return best
}

// editDistanceAtMostOne reports whether two options differ by a single
// character — one typo, the case worth guessing about.
func editDistanceAtMostOne(a, b string) bool {
	if a == b {
		return true
	}
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] == b[i] {
			continue
		}
		if len(a) == len(b) {
			return a[i+1:] == b[i+1:]
		}
		return a[i:] == b[i+1:]
	}
	return true
}

// boolFlagTargets maps every on/off option to the field it sets. Extracted from
// parseBoolFlags so the unknown-option check reads the same table the parser
// does, rather than a hand-kept copy that would drift (#152).
func boolFlagTargets(cfg *config.Config) map[string]*bool {
	return map[string]*bool{
		"--zip": &cfg.Zip, "-zip": &cfg.Zip,
		"--targz": &cfg.TarGz, "--tarxz": &cfg.TarXz,
		"--tls-auto": &cfg.TLSAuto, "--gzip": &cfg.Gzip, "--http3": &cfg.HTTP3,
		"--sanitize-html": &cfg.SanitizeHTML,
		"--auto-excerpt":  &cfg.AutoExcerpt,
		"--webp":          &cfg.WebP, "-webp": &cfg.WebP,
		"--webp-keep-original": &cfg.WebPKeepOriginal,
		"--reconvert-images":   &cfg.ReconvertImages,
		"--images-gc":          &cfg.ImagesGC, "--images-gc-dry": &cfg.ImagesGCDry,
		"--watch": &cfg.Watch, "-watch": &cfg.Watch,
		"--http": &cfg.HTTP, "-http": &cfg.HTTP,
		"--sitemap-off": &cfg.SitemapOff, "--robots-off": &cfg.RobotsOff,
		"--not-found-off": &cfg.NotFoundOff,
		"--pretty-html":   &cfg.PrettyHTML, "--pretty": &cfg.PrettyHTML,
		"--relative-links": &cfg.RelativeLinks,
		"--minify-all":     &cfg.MinifyAll,
		"--minify-html":    &cfg.MinifyHTML, "--minify-css": &cfg.MinifyCSS, "--minify-js": &cfg.MinifyJS,
		"--sourcemap": &cfg.SourceMap, "--fingerprint": &cfg.Fingerprint,
		"--scss":             &cfg.SCSS,
		"--lastmod-from-git": &cfg.LastmodFromGit,
		"--math":             &cfg.Math, "--feed": &cfg.Feed,
		"--highlight": &cfg.Highlight, "--toc": &cfg.TOC,
		"--search-index": &cfg.SearchIndex, "--seo": &cfg.SEO,
		"--webmcp": &cfg.WebMCP,
		"--strict": &cfg.Strict, "--route-manifest": &cfg.RouteManifest, // #62
		"--edit":         &cfg.Edit,         // GO-102: the preview server becomes an editor
		"--incremental":  &cfg.Incremental,  // GO-094: narrow a build to what changed
		"--notify":       &cfg.Notify,       // #1.8.16 announce new/changed posts
		"--mddb-watch":   &cfg.Mddb.Watch,   // bool flag, not an =value flag (GO-018)
		"--mddb-trusted": &cfg.Mddb.Trusted, // skip the default sanitizer for MDDB content (SEC-003)
		"--clean":        &cfg.Clean,
		"--quiet":        &cfg.Quiet, "-q": &cfg.Quiet,
		// External sources (docs/EXTERNAL_SOURCES.md)
		"--offline":                  &cfg.ExternalSources.Offline,
		"--refresh-external-sources": &cfg.ExternalSources.Refresh,
		"--clear-external-cache":     &cfg.ExternalSources.ClearCache,
	}
}

// boolFlagNames lists the toggles by name.
func boolFlagNames(cfg *config.Config) []string {
	names := make([]string, 0, 64)
	for name := range boolFlagTargets(cfg) {
		names = append(names, name)
	}
	return names
}

// logRunningVersion announces the build's own version. Silent under --quiet,
// which exists so a build emits nothing but its exit code.
func logRunningVersion(cfg *config.Config) {
	if cfg.Quiet {
		return
	}
	fmt.Printf("🧱 ssg %s · %s\n", Version, licenseSPDX)
}

// toGeneratorOutputs converts the configured custom output formats (GO-092).
func toGeneratorOutputs(in []config.CustomOutput) []generator.CustomOutput {
	out := make([]generator.CustomOutput, 0, len(in))
	for _, c := range in {
		out = append(out, generator.CustomOutput{
			Name: c.Name, Suffix: c.Suffix, MIME: c.MIME, Template: c.Template,
		})
	}
	return out
}

// siteOrigin is the absolute origin the site is served at ("" without a
// domain), the form an absolute og:image starts with (#350).
func siteOrigin(domain string) string {
	domain = strings.Trim(strings.TrimSpace(domain), "/")
	if domain == "" {
		return ""
	}
	return "https://" + domain
}
