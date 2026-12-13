package langserver

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sourcegraph/jsonrpc2"
)

func TestReviewWorkspaceFoldersAddOnlyAndRemoveTwo(t *testing.T) {
	h := &langHandler{folders: []string{"/a", "/b", "/c"}}
	if _, err := h.didChangeWorkspaceFolders(&DidChangeWorkspaceFoldersParams{
		Event: WorkspaceFoldersChangeEvent{Added: []WorkspaceFolder{{URI: "file:///d"}}},
	}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(h.folders, ","); got != "/a,/b,/c,/d" {
		t.Fatalf("added-only: got %q want /a,/b,/c,/d", got)
	}
	if _, err := h.didChangeWorkspaceFolders(&DidChangeWorkspaceFoldersParams{
		Event: WorkspaceFoldersChangeEvent{Removed: []WorkspaceFolder{{URI: "file:///a"}, {URI: "file:///b"}}},
	}); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(h.folders, ","); got != "/c,/d" {
		t.Fatalf("removed-two: got %q want /c,/d", got)
	}
}

func TestReviewInitializeWorkspaceFolders(t *testing.T) {
	h := &langHandler{
		logger:      log.New(log.Writer(), "", log.LstdFlags),
		configs:     map[string][]Language{},
		folders:     []string{},
		files:       map[DocumentURI]*File{},
		rootMarkers: []string{},
	}
	params, _ := json.Marshal(map[string]any{
		"workspaceFolders": []map[string]string{{"uri": "file:///work/one", "name": "one"}},
		"rootUri":          "untitled:Untitled-1",
	})
	rp := json.RawMessage(params)
	req := &jsonrpc2.Request{Params: &rp}
	if _, err := h.handleInitialize(context.Background(), nil, req); err != nil {
		t.Fatalf("initialize with untitled rootUri + workspaceFolders failed: %v", err)
	}
	if len(h.folders) != 1 || h.folders[0] != "/work/one" {
		t.Fatalf("folders = %v, want [/work/one]", h.folders)
	}
	if h.rootPath != "/work/one" {
		t.Fatalf("rootPath = %q, want /work/one (first workspace folder)", h.rootPath)
	}
}

func TestReviewLoadConfigEmptyNullAndNumericDuration(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	cfg, err := LoadConfig(write("empty.yaml", ""))
	if err != nil || cfg == nil || cfg.Commands == nil || cfg.Languages == nil || cfg.RootMarkers == nil {
		t.Fatalf("empty config: cfg=%v err=%v", cfg != nil, err)
	}
	cfg, err = LoadConfig(write("nulls.yaml", "version: 2\ncommands:\nlanguages:\nroot-markers:\n"))
	if err != nil || cfg.Commands == nil || cfg.Languages == nil || cfg.RootMarkers == nil {
		t.Fatalf("null sections: err=%v cmdsNil=%v langNil=%v rootsNil=%v", err,
			cfg == nil || cfg.Commands == nil, cfg == nil || cfg.Languages == nil, cfg == nil || cfg.RootMarkers == nil)
	}
	cfg, err = LoadConfig(write("num.yaml", "version: 2\nlint-debounce: 100\n"))
	if err != nil {
		t.Fatalf("numeric duration: %v", err)
	}
	if cfg.LintDebounce != Duration(100) {
		t.Fatalf("numeric duration = %v, want 100ns", time.Duration(cfg.LintDebounce))
	}
}

func TestReviewShellQuotePath(t *testing.T) {
	if runtimeGOOSIsWindows() {
		if got := shellQuotePath(`C:\a b\c.txt`); got != `"C:\a b\c.txt"` {
			t.Fatalf("windows quote = %q", got)
		}
		return
	}
	if got := shellQuotePath("/tmp/a b;echo pwned.txt"); got != `'/tmp/a b;echo pwned.txt'` {
		t.Fatalf("posix quote = %q", got)
	}
	if got := shellQuotePath("/tmp/it's.txt"); got != `'/tmp/it'\''s.txt'` {
		t.Fatalf("posix quote with embedded quote = %q", got)
	}
	cmd := replaceCommandInputFilename("tool ${INPUT}", "/tmp/a b;echo pwned.txt", "/tmp/ro ot")
	if strings.Contains(cmd, ";echo") && !strings.Contains(cmd, `'/tmp/a b;echo pwned.txt'`) {
		t.Fatalf("command not safely quoted: %s", cmd)
	}
}

func runtimeGOOSIsWindows() bool { return strings.EqualFold(os.Getenv("GOOS"), "windows") }

func TestReviewFindRootPathBoundary(t *testing.T) {
	h := &langHandler{folders: []string{"/home/u/proj"}, rootPath: "/fallback"}
	if got := h.findRootPath("/home/u/project2/main.go", Language{}); got != "/fallback" {
		t.Fatalf("prefix-without-boundary matched: got %q", got)
	}
	if got := h.findRootPath("/home/u/proj/main.go", Language{}); got != "/home/u/proj" {
		t.Fatalf("genuine subpath: got %q", got)
	}
}

func TestReviewLintClampsNegativeLine(t *testing.T) {
	base, _ := os.Getwd()
	file := filepath.Join(base, "foo")
	uri := toURI(file)
	h := &langHandler{
		logger:   log.New(log.Writer(), "", log.LstdFlags),
		rootPath: base,
		configs: map[string][]Language{"vim": {{
			LintCommand:        `echo ` + file + `:1:1:msg`,
			LintIgnoreExitCode: true,
			LintStdin:          true,
			LintFormats:        []string{"%f:%l:%c:%m"},
			LintOffset:         5,
		}}},
		files:             map[DocumentURI]*File{uri: {LanguageID: "vim", Text: "abnormal!\n"}},
		lastPublishedURIs: make(map[string]map[DocumentURI]struct{}),
	}
	d, err := h.lint(context.Background(), uri, eventTypeChange)
	if err != nil {
		t.Fatal(err)
	}
	if len(d[uri]) != 1 || d[uri][0].Range.Start.Line != 0 {
		t.Fatalf("diagnostics = %+v, want one at clamped line 0", d[uri])
	}
}

func TestReviewFormatDebounceIsPerDocument(t *testing.T) {
	base, _ := os.Getwd()
	uri1 := toURI(filepath.Join(base, "one"))
	uri2 := toURI(filepath.Join(base, "two"))
	cfg := Language{FormatCommand: "printf 'formatted\\n'"}
	h := &langHandler{
		logger:         log.New(log.Writer(), "", log.LstdFlags),
		rootPath:       base,
		formatDebounce: time.Hour,
		configs:        map[string][]Language{"vim": {cfg}},
		files: map[DocumentURI]*File{
			uri1: {LanguageID: "vim", Text: "one\n"},
			uri2: {LanguageID: "vim", Text: "two\n"},
		},
	}
	rng := Range{Position{-1, -1}, Position{-1, -1}}
	edits1, err := h.rangeFormatRequest(uri1, rng, FormattingOptions{})
	if err != nil || len(edits1) == 0 {
		t.Fatalf("first format: edits=%v err=%v", edits1, err)
	}
	edits2, err := h.rangeFormatRequest(uri2, rng, FormattingOptions{})
	if err != nil || len(edits2) == 0 {
		t.Fatalf("second file format was debounced away: edits=%v err=%v", edits2, err)
	}
}

func TestReviewCloseFileDropsPendingLint(t *testing.T) {
	uri := DocumentURI("file:///x")
	h := &langHandler{
		files:        map[DocumentURI]*File{uri: {LanguageID: "vim", Text: "x"}},
		pendingLints: map[DocumentURI]eventType{uri: eventTypeChange},
	}
	if err := h.closeFile(uri); err != nil {
		t.Fatal(err)
	}
	if _, ok := h.files[uri]; ok {
		t.Fatal("file not removed")
	}
	if _, ok := h.pendingLints[uri]; ok {
		t.Fatal("pending lint for closed file not removed")
	}
}
