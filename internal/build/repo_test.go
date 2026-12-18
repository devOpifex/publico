package build

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"publico/internal/site"
)

func TestParseRepo(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:devOpifex/publico.git":          "https://github.com/devOpifex/publico GitHub",
		"https://github.com/devOpifex/publico.git":      "https://github.com/devOpifex/publico GitHub",
		"https://user:secret-token@github.com/o/r.git":  "https://github.com/o/r GitHub",
		"ssh://git@gitlab.example.com:2222/group/sub/r": "https://gitlab.example.com/group/sub/r GitLab",
		"https://codeberg.org/Opifex/publico/":          "https://codeberg.org/Opifex/publico Codeberg",
		"git@git.example.org:team/proj":                 "https://git.example.org/team/proj Source",
		"/srv/git/repo.git":                             "",
		"../other":                                      "",
		"file:///srv/git/repo.git":                      "",
		"https://github.com/":                           "",
		"":                                              "",
	} {
		got := ""
		if r := ParseRepo(in); r != nil {
			got = r.URL + " " + r.Name
		}
		if got != want {
			t.Errorf("ParseRepo(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestDetectRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	if DetectRepo(dir) != nil {
		t.Error("non-repo should give nil")
	}
	for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://bot:tok@github.com/o/r.git"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	r := DetectRepo(filepath.Join(dir)) // also works from subfolders via git -C
	if r == nil || r.URL != "https://github.com/o/r" {
		t.Fatalf("DetectRepo = %+v", r)
	}

	s, err := site.Scan("../../testdata/docs")
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := Build(Config{In: "../../testdata/docs", Out: out, Repo: r}, s); err != nil {
		t.Fatal(err)
	}
	page := read(t, out, "examples/example-1.html")
	if !strings.Contains(page, `<a class="pb-repo" href="https://github.com/o/r">GitHub</a>`) {
		t.Error("header link missing")
	}
	if strings.Contains(page, "tok") {
		t.Error("credentials leaked into output")
	}
}
