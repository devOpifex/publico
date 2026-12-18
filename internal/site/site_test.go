package site

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseName(t *testing.T) {
	tests := []struct {
		in    string
		order int
		slug  string
	}{
		{"0-get-started.md", 0, "get-started"},
		{"12-foo-bar.md", 12, "foo-bar"},
		{"1-examples", 1, "examples"},
		{"readme.md", Unordered, "readme"},
		{"2024.md", Unordered, "2024"},
		{"3-.md", Unordered, "3-"},
		{"-x.md", Unordered, "-x"},
	}
	for _, tt := range tests {
		order, slug := ParseName(tt.in)
		if order != tt.order || slug != tt.slug {
			t.Errorf("ParseName(%q) = %d, %q; want %d, %q", tt.in, order, slug, tt.order, tt.slug)
		}
	}
}

func TestTitleFromSlug(t *testing.T) {
	for in, want := range map[string]string{
		"get-started": "Get started",
		"api_ref":     "Api ref",
		"":            "",
	} {
		if got := TitleFromSlug(in); got != want {
			t.Errorf("TitleFromSlug(%q) = %q; want %q", in, got, want)
		}
	}
}

func write(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(root, f)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("# x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestScan(t *testing.T) {
	s, err := Scan("../../testdata/docs")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range s.Root.Children {
		got = append(got, c.OutPath)
	}
	want := "get-started.html examples faq.html reference"
	if strings.Join(got, " ") != want {
		t.Errorf("root children = %v; want %s", got, want)
	}
	ex := s.Root.Children[1]
	if ex.Index.OutPath != "examples/index.html" || ex.Children[1].OutPath != "examples/example-2.html" {
		t.Errorf("examples: index %s, child %s", ex.Index.OutPath, ex.Children[1].OutPath)
	}
	if s.OutPaths["logo.svg"] != "logo.svg" {
		t.Errorf("asset not registered: %v", s.Assets)
	}
	if len(s.Pages) != 10 {
		t.Errorf("pages = %d; want 10", len(s.Pages))
	}
}

func TestScanMissingIndex(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "index.md", "a/0-x.md", "b/index.md", "b/c/0-y.md")
	_, err := Scan(dir)
	if err == nil {
		t.Fatal("want error")
	}
	msg := err.Error()
	if !strings.Contains(msg, filepath.Join(dir, "a")+": missing index.md") ||
		!strings.Contains(msg, filepath.Join(dir, "b", "c")+": missing index.md") {
		t.Errorf("error should list both dirs: %v", msg)
	}
}

func TestScanDuplicateSlug(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "index.md", "0-foo.md", "1-foo.md")
	if _, err := Scan(dir); err == nil || !strings.Contains(err.Error(), "both map to") {
		t.Fatalf("want duplicate error, got %v", err)
	}
}

func TestScanSkipsDotfilesAndOverrides(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "index.md", ".hidden/x.md", "style.css", "template.html", "sub/index.md", "sub/style.css")
	s, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.StyleOverride == "" || s.TemplateOverride == "" {
		t.Error("overrides not detected")
	}
	if len(s.Assets) != 1 || s.Assets[0].OutPath != "sub/style.css" {
		t.Errorf("assets = %v", s.Assets)
	}
}
