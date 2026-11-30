package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/oyasmi/trilium-cli/internal/etapi/etapitest"
)

func TestHelpSearchShowsFlagsAndSyntax(t *testing.T) {
	s := newSession(t)
	out, errs, code := s.exec("", "help", "search")
	if code != 0 || errs != "" {
		t.Fatalf("exit %d errs=%q", code, errs)
	}
	for _, want := range []string{"Usage: trilium search", "Flags:", "--in", "--sort", "--fast", "Quoting rule"} {
		if !strings.Contains(out, want) {
			t.Errorf("help search missing %q:\n%s", want, out)
		}
	}
}

func TestSearchHelpMatchesSkillReference(t *testing.T) {
	skillPath := filepath.Join("..", "..", "skills", "trilium", "references", "search.md")
	got, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("read %s: %v", skillPath, err)
	}
	if string(got) != searchHelp {
		t.Errorf("%s has drifted from internal/cli/help/search.md; keep both in sync", skillPath)
	}
}

func TestBackupExampleValid(t *testing.T) {
	s := newSession(t)
	seed(s)
	out, errs, code := s.exec("", "help", "backup")
	if code != 0 || errs != "" {
		t.Fatalf("help backup: exit %d errs=%q", code, errs)
	}
	if !strings.Contains(out, "trilium backup before_cleanup") {
		t.Fatalf("expected valid backup example, got:\n%s", out)
	}
	out, errs, code = s.exec("", "backup", "before_cleanup")
	if code != 0 || errs != "" || !strings.Contains(out, "backup-before_cleanup.db") {
		t.Errorf("backup example failed: exit=%d out=%q errs=%q", code, out, errs)
	}
}

func TestSearchFixes(t *testing.T) {
	s := newSession(t)
	projects, _, _ := seed(s)

	// Negative limits are rejected across search, ls, and history.
	for _, args := range [][]string{{"search", "x", "-n", "-1"}, {"ls", "-n", "-1"}, {"history", "-n", "-1"}} {
		_, errs, code := s.exec("", args...)
		if code != 2 || !strings.Contains(errs, "-n must be 0 or more") {
			t.Errorf("%v: exit=%d errs=%q", args, code, errs)
		}
	}

	// When filtering drops system notes from a capped server response, the
	// truncation message must report len(notes), not limit.
	out, errs, code := s.exec("", "search", `note.noteId != ""`, "-n", "2")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	wantPrefix := string(rune('0'+len(lines))) + " shown; more available"
	if !strings.Contains(errs, wantPrefix) {
		t.Errorf("got %d lines but stderr was %q (want %q)", len(lines), errs, wantPrefix)
	}

	// --in excludes the ancestor itself without losing rows at -n 1.
	out, errs, code = s.exec("", "search", `note.noteId != ""`, "--in", projects, "-n", "1")
	if code != 0 || len(strings.Split(strings.TrimSpace(out), "\n")) != 1 || !strings.Contains(errs, "1 shown; more available") {
		t.Errorf("--in -n 1: exit=%d out=%q errs=%q", code, out, errs)
	}

	// needsQuotes must not give false hints for numbers or relative dates.
	for _, q := range []string{"#due <= TODAY-7", "#created >= NOW-3600", "#month = MONTH-1", "#year = YEAR-2", "#temp = -5", "#score >= 3.5"} {
		if needsQuotes(q) {
			t.Errorf("needsQuotes(%q) = true, want false", q)
		}
	}
	for _, q := range []string{"note.title = hello.py", "#date >= 2026-10-01", "#tag=my-tag"} {
		if !needsQuotes(q) {
			t.Errorf("needsQuotes(%q) = false, want true", q)
		}
	}
}

func TestAppendKeptDuplicatePiece(t *testing.T) {
	s := newSession(t)
	_, meeting, _ := seed(s)
	s.srv.SetContent(meeting, []byte("<p>done</p>"))
	once := sync.Once{}
	s.srv.AfterWrite = func(srv *etapitest.Server, id string) {
		// Another writer overwrites our append with a version that still has
		// only the ORIGINAL "<p>done</p>" plus their own paragraph.
		once.Do(func() { srv.SetContent(id, []byte("<p>done</p><p>other</p>")) })
	}
	_, errs, code := s.exec("", "append", meeting, "<p>done</p>")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if got := string(s.srv.Content(meeting)); got != "<p>done</p><p>other</p><p>done</p>" {
		t.Errorf("duplicate piece lost: got %q", got)
	}
}

func TestGetPreValidationAndErrorOrder(t *testing.T) {
	s := newSession(t)
	seed(s)

	// -c with multiple notes must fail BEFORE setup() resolves @shortcuts.
	s.srv.Calls = nil
	_, errs, code := s.exec("", "get", "@today", "@tomorrow", "-c")
	if code != 2 || !strings.Contains(errs, "-c can't separate") {
		t.Fatalf("exit=%d errs=%q", code, errs)
	}
	if len(s.srv.Calls) != 0 {
		t.Errorf("must not contact server on usage error, made calls: %v", s.srv.Calls)
	}

	// Multiple missing notes must report errors in argument order.
	_, errs, code = s.exec("", "get", "missingA", "missingB", "missingC")
	if code != 3 {
		t.Fatalf("exit=%d errs=%q", code, errs)
	}
	iA, iB, iC := strings.Index(errs, "missingA"), strings.Index(errs, "missingB"), strings.Index(errs, "missingC")
	if iA < 0 || iA >= iB || iB >= iC {
		t.Errorf("errors out of order (%d, %d, %d):\n%s", iA, iB, iC, errs)
	}
}

func TestMvExistingCloneRejected(t *testing.T) {
	s := newSession(t)
	projects, _, script := seed(s)
	archive := s.srv.Add("archive1", "root", "Archive", "book", "", "")
	if _, errs, code := s.exec("", "branch", "add", script, archive, "--prefix", "KEEP: "); code != 0 {
		t.Fatalf("branch add: %s", errs)
	}
	_, errs, code := s.exec("", "mv", script, archive, "--from", projects)
	if code != 2 || !strings.Contains(errs, "already placed under archive1") || !strings.Contains(errs, "branch rm") {
		t.Errorf("mv into existing clone: exit=%d errs=%q", code, errs)
	}
	// Existing prefix under archive1 must remain intact.
	out, _, _ := s.exec("", "branch", "ls", script)
	if !strings.Contains(out, "KEEP: ") {
		t.Errorf("existing branch prefix was modified:\n%s", out)
	}
}

func TestRevAndAttBinaryAndProtected(t *testing.T) {
	s := newSession(t)
	_, meeting, _ := seed(s)
	protRev := s.srv.AddRevision(meeting, "text", "text/html", "[protected]", []byte("secret"), true)
	badUTF8Rev := s.srv.AddRevision(meeting, "file", "text/plain", "corrupt.txt", []byte{0xff, 0xfe, 0x00}, false)
	badUTF8Att := s.srv.AddAttachment(meeting, "file", "text/plain", "corrupt.txt", []byte{0xff, 0xfe, 0x00})

	// Protected revision: shows protected header, never fetches content.
	s.srv.Calls = nil
	out, errs, code := s.exec("", "rev", "get", protRev)
	if code != 0 || errs != "" || !strings.Contains(out, "protected: yes") || strings.Contains(out, "secret") {
		t.Errorf("protected rev get: exit=%d out=%q errs=%q", code, out, errs)
	}
	for _, c := range s.srv.Calls {
		if strings.HasSuffix(c, "/content") {
			t.Errorf("protected revision content must not be fetched: %v", s.srv.Calls)
		}
	}
	if _, errs, code := s.exec("", "rev", "get", protRev, "--text"); code != 1 || !strings.Contains(errs, "protected") {
		t.Errorf("protected rev --text: exit=%d errs=%q", code, errs)
	}
	if _, errs, code := s.exec("", "rev", "get", protRev, "-o", "p.html"); code != 1 || !strings.Contains(errs, "protected") {
		t.Errorf("protected rev -o: exit=%d errs=%q", code, errs)
	}

	// Non-UTF-8 content in a text/plain revision or attachment must not be printed.
	out, errs, code = s.exec("", "rev", "get", badUTF8Rev)
	if code != 0 || !strings.Contains(out, "content: binary") || strings.Contains(out, "\xff") {
		t.Errorf("binary rev get: exit=%d out=%q errs=%q", code, out, errs)
	}
	if _, errs, code := s.exec("", "att", "get", badUTF8Att); code != 1 || !strings.Contains(errs, "binary") {
		t.Errorf("binary att get: exit=%d errs=%q", code, errs)
	}
}

func TestLsEmptyAndClonedDedupe(t *testing.T) {
	s := newSession(t)
	_, _, script := seed(s)

	// Empty note should only make 1 request (GetNote), skipping Search.
	s.srv.Calls = nil
	_, errs, code := s.exec("", "ls", script)
	if code != 0 || !strings.Contains(errs, "no matches") {
		t.Fatalf("empty ls: exit=%d errs=%q", code, errs)
	}
	if len(s.srv.Calls) != 1 {
		t.Errorf("empty ls should skip Search, made %d calls: %v", len(s.srv.Calls), s.srv.Calls)
	}

	// A hidden note cloned into two siblings at depth 1 must only be fetched
	// once by fetchMissing when listing depth 2.
	p := s.srv.Add("top1", "root", "Top", "book", "", "")
	c1 := s.srv.Add("sub1", p, "Sub 1", "book", "", "")
	c2 := s.srv.Add("sub2", p, "Sub 2", "book", "", "")
	if _, errs, code := s.exec("", "branch", "add", "_options", c1, "--force"); code != 0 {
		t.Fatalf("clone 1: %s", errs)
	}
	if _, errs, code := s.exec("", "branch", "add", "_options", c2, "--force"); code != 0 {
		t.Fatalf("clone 2: %s", errs)
	}
	s.srv.Calls = nil
	out, errs, code := s.exec("", "ls", p, "-d", "2", "--all")
	if code != 0 || errs != "" {
		t.Fatalf("cloned ls: exit=%d errs=%q", code, errs)
	}
	if strings.Count(out, "_options") != 2 {
		t.Errorf("expected _options shown under both clones:\n%s", out)
	}
	fetches := 0
	for _, c := range s.srv.Calls {
		if c == "GET /etapi/notes/_options" {
			fetches++
		}
	}
	if fetches != 1 {
		t.Errorf("expected 1 fetch of _options, got %d: %v", fetches, s.srv.Calls)
	}
}

func TestAttrParsingAndSafeHint(t *testing.T) {
	s := newSession(t)
	_, meeting, _ := seed(s)

	// "--json" after "--" must NOT enable JSON mode.
	_, errs, code := s.exec("", "attr", meeting, "--", "--json")
	if code != 2 || strings.HasPrefix(errs, "{") {
		t.Errorf("-- --json should stay in text error mode: exit=%d errs=%q", code, errs)
	}

	// Boolean flags with =true/=false work cleanly.
	out, errs, code := s.exec("", "attr", meeting, "--all=true", "--json=true")
	if code != 0 || errs != "" || !strings.Contains(out, `"name":"project"`) {
		t.Errorf("--all=true --json=true: exit=%d out=%q errs=%q", code, out, errs)
	}

	// Changing inheritability with the SAME value: if removing the old copy
	// fails, the hint must warn that -<op> would delete both.
	s.srv.Fail = "DELETE /etapi/attributes"
	_, errs, code = s.exec("", "attr", meeting, "#status(inheritable)=draft")
	s.srv.Fail = ""
	if code != 1 || !strings.Contains(errs, "would remove both") {
		t.Errorf("same-value inheritability failure hint: exit=%d errs=%q", code, errs)
	}
}

func TestCreateWhitespaceAgentAndReservedRoot(t *testing.T) {
	s := newSession(t)
	projects, _, _ := seed(s)

	// Whitespace-only TRILIUM_AGENT must not create an empty #agent label.
	s.env["TRILIUM_AGENT"] = "   \t  "
	out, errs, code := s.exec("", "--json", "create", "NoAgent", "<p>x</p>", "-p", projects)
	if code != 0 || errs != "" || strings.Contains(out, `"name":"agent"`) {
		t.Errorf("whitespace TRILIUM_AGENT created agent attr: exit=%d out=%q errs=%q", code, out, errs)
	}

	// --id root must be rejected locally without hitting the server.
	s.srv.Calls = nil
	_, errs, code = s.exec("", "create", "Root", "<p>x</p>", "--id", "root")
	if code != 2 || !strings.Contains(errs, `reserved ID "root"`) || len(s.srv.Calls) != 0 {
		t.Errorf("--id root: exit=%d errs=%q calls=%v", code, errs, s.srv.Calls)
	}
}

func TestFileNameSafety(t *testing.T) {
	for in, want := range map[string]string{
		"CON":        "_CON",
		"nul":        "_nul",
		"Com1":       "_Com1",
		"lpt9.notes": "_lpt9.notes",
		"console":    "console",
	} {
		if got := fileName(in, "fb"); got != want {
			t.Errorf("fileName(%q) = %q, want %q", in, got, want)
		}
	}
	longTitle := strings.Repeat("笔记标题", 80) // 960 bytes UTF-8
	got := fileName(longTitle, "fb")
	if len(got) > maxFileNameBytes || len(got) == 0 || !strings.HasPrefix(longTitle, got) {
		t.Errorf("long UTF-8 fileName invalid: len=%d got=%q", len(got), got)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "out.bin")
	if err := os.WriteFile(target, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Failing write must preserve the original file and clean up temp files.
	wantErr := errors.New("stream broke")
	if _, err := WriteFileAtomic(target, func(w io.Writer) (int64, error) {
		_, _ = w.Write([]byte("partial"))
		return 7, wantErr
	}); !errors.Is(err, wantErr) {
		t.Fatalf("got %v, want %v", err, wantErr)
	}
	got, _ := os.ReadFile(target)
	if string(got) != "original" {
		t.Errorf("original file corrupted: %q", got)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("temp file leaked: %v", entries)
	}

	// Successful write atomically replaces the target.
	n, err := WriteFileAtomic(target, func(w io.Writer) (int64, error) {
		k, err := w.Write([]byte("updated"))
		return int64(k), err
	})
	if err != nil || n != 7 {
		t.Fatalf("WriteFileAtomic: n=%d err=%v", n, err)
	}
	got, _ = os.ReadFile(target)
	if string(got) != "updated" {
		t.Errorf("target content: %q", got)
	}
}

func TestInfoAuthFirst(t *testing.T) {
	s := newSession(t)
	s.env["TRILIUM_ETAPI_TOKEN"] = "wrong"
	s.srv.Calls = nil
	_, _, code := s.exec("", "info")
	if code != 1 {
		t.Fatalf("want exit 1, got %d", code)
	}
	if len(s.srv.Calls) != 1 || s.srv.Calls[0] != "GET /etapi/app-info" {
		t.Errorf("info with bad token should only hit app-info once, got: %v", s.srv.Calls)
	}
}

func TestReview2Golden(t *testing.T) {
	s := newSession(t)
	projects, meeting, script := seed(s)
	archive := s.srv.Add("archive1", "root", "Archive", "book", "", "")
	protRev := s.srv.AddRevision(meeting, "text", "text/html", "[protected]", []byte("secret"), true)

	s.run("get", "missingA", "missingB")
	s.run("get", "@today", "@tomorrow", "-c")
	s.run("branch", "add", script, archive)
	s.run("mv", script, archive, "--from", projects)
	s.run("search", "#due <= TODAY-7")
	s.run("search", "x", "-n", "-1")
	s.run("create", "Root", "<p>x</p>", "--id", "root")
	s.run("rev", "get", protRev)
	s.run("backup", "before_cleanup")
	s.golden("review2")
}
