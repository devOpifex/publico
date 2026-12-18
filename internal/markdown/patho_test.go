package markdown

import (
	"strings"
	"testing"
	"time"
)

func TestPathological(t *testing.T) {
	n := 5000
	cases := map[string]string{
		"open brackets": strings.Repeat("[", n),
		"nested links":  strings.Repeat("[", n) + "a" + strings.Repeat("](b)", n),
		"bracket pairs": strings.Repeat("[a]", n),
		"stars":         strings.Repeat("*a ", n),
		"alt stars":     strings.Repeat("*a_", n),
		"backticks":     strings.Repeat("`a``", n),
		"nested quotes": strings.Repeat(">", n) + " a",
		"nested lists":  strings.Repeat("- ", n) + "a",
		"deep list lines": func() string {
			var b strings.Builder
			for i := range 500 {
				b.WriteString(strings.Repeat("  ", i) + "- a\n")
			}
			return b.String()
		}(),
		"lazy quote": "> a\n" + strings.Repeat("b\n", n),
		"entities":   strings.Repeat("&", n),
		"angles":     strings.Repeat("<", n),
	}
	for name, in := range cases {
		start := time.Now()
		Render(Parse([]byte(in)), Options{})
		if d := time.Since(start); d > time.Second {
			t.Errorf("%s: took %s", name, d)
		} else {
			t.Logf("%s: %s", name, d)
		}
	}
}
