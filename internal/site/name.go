package site

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Unordered is the order given to names without a numeric prefix,
// so they sort after all numbered entries.
const Unordered = math.MaxInt

// ParseName splits a file or directory name of the form {int}-{name}[.md]
// into its order and slug: "0-get-started.md" -> (0, "get-started").
// Names without a numeric prefix return (Unordered, name).
func ParseName(name string) (order int, slug string) {
	base := strings.TrimSuffix(name, ".md")
	i := 0
	for i < len(base) && base[i] >= '0' && base[i] <= '9' {
		i++
	}
	if i > 0 && i < len(base)-1 && base[i] == '-' {
		if n, err := strconv.Atoi(base[:i]); err == nil {
			return n, base[i+1:]
		}
	}
	return Unordered, base
}

// TitleFromSlug turns a slug into a readable title: "get-started" -> "Get started".
func TitleFromSlug(slug string) string {
	s := strings.NewReplacer("-", " ", "_", " ").Replace(slug)
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}
