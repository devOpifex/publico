package rd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestCorpus parses every man/*.Rd in the packages listed in $RD_DIRS and
// reports files whose output looks mis-parsed. Skipped when unset.
func TestCorpus(t *testing.T) {
	dirs := strings.Fields(os.Getenv("RD_DIRS"))
	if len(dirs) == 0 {
		t.Skip()
	}
	leftover := regexp.MustCompile(`\\[a-zA-Z]+\{`)
	total, bad := 0, 0
	for _, d := range dirs {
		files, _ := filepath.Glob(filepath.Join(d, "man", "*.Rd"))
		for _, f := range files {
			src, _ := os.ReadFile(f)
			doc := Parse(src)
			out := doc.HTML(Options{Link: func(string) (string, bool) { return "x", true }})
			total++
			var probs []string
			if doc.Name == "" || doc.Title == "" {
				probs = append(probs, "no name/title")
			}
			// Strip code blocks: R code can legitimately contain backslashes.
			prose := regexp.MustCompile(`(?s)<pre.*?</pre>`).ReplaceAllString(out, "")
			if m := leftover.FindString(prose); m != "" {
				probs = append(probs, "leftover "+m)
			}
			if !strings.Contains(string(src), `\keyword{`) == false && len(doc.Keywords) == 0 {
				probs = append(probs, "keywords lost (brace mismatch?)")
			}
			if len(probs) > 0 {
				bad++
				if bad <= 25 {
					t.Logf("%s: %s", f, strings.Join(probs, "; "))
				}
			}
		}
	}
	t.Logf("%d files, %d with problems", total, bad)
}
