package build

import (
	"context"
	"net/url"
	"os/exec"
	"strings"
	"time"
)

// Repo is a link to the project's source repository.
type Repo struct {
	URL  string // web URL, e.g. https://github.com/owner/name
	Name string // link label: "GitHub", "GitLab", "Codeberg" or "Source"
}

// DetectRepo returns the web URL of the "origin" remote of the git
// repository containing dir, or nil when dir is not in a git repository,
// has no origin, or git is not installed.
func DetectRepo(dir string) *Repo {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "remote", "get-url", "origin").Output()
	if err != nil {
		return nil
	}
	return ParseRepo(strings.TrimSpace(string(out)))
}

// ParseRepo turns a git remote or web URL into a Repo. SSH remotes
// (git@host:owner/name.git, ssh://git@host/owner/name) become https URLs;
// credentials and a trailing .git are removed. It returns nil for remotes
// with no web page, such as local paths.
func ParseRepo(remote string) *Repo {
	remote = strings.TrimSpace(remote)
	if remote == "" {
		return nil
	}
	// scp-like syntax: [user@]host:path
	if !strings.Contains(remote, "://") {
		hostPart, path, ok := strings.Cut(remote, ":")
		if !ok || strings.ContainsAny(hostPart, "/\\") {
			return nil // local path
		}
		if i := strings.LastIndexByte(hostPart, '@'); i >= 0 {
			hostPart = hostPart[i+1:]
		}
		remote = "https://" + hostPart + "/" + strings.TrimPrefix(path, "/")
	}
	u, err := url.Parse(remote)
	if err != nil || u.Host == "" {
		return nil
	}
	switch u.Scheme {
	case "http", "https", "ssh", "git", "git+ssh", "ssh+git":
	default:
		return nil
	}
	u.Scheme = "https"
	u.User = nil // never publish credentials
	u.Host = u.Hostname()
	u.Path = strings.TrimSuffix(strings.TrimSuffix(u.Path, "/"), ".git")
	u.RawQuery, u.Fragment = "", ""
	if strings.Trim(u.Path, "/") == "" {
		return nil
	}
	name := "Source"
	switch host := strings.ToLower(u.Host); {
	case host == "github.com":
		name = "GitHub"
	case strings.Contains(host, "gitlab"):
		name = "GitLab"
	case host == "codeberg.org":
		name = "Codeberg"
	case host == "bitbucket.org":
		name = "Bitbucket"
	}
	return &Repo{URL: u.String(), Name: name}
}
