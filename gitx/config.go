package gitx

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
)

// Remote is a single [remote "name"] entry from .git/config.
type Remote struct {
	Name    string
	URL     string
	URLs    []string
	PushURL string
	Fetch   string
}

// Config is the subset of .git/config that git-tools consumes.
type Config struct {
	Remotes        []Remote
	RepositoryName string
}

// ParseConfig reads .git/config syntax and extracts remotes. Remote sections
// without a url are ignored; a config with no remotes returns ErrNoRemotes.
func ParseConfig(r io.Reader) (*Config, error) {
	scanner := bufio.NewScanner(r)
	var (
		order   []string
		byName  = make(map[string]*Remote)
		current *Remote
	)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			current = nil
			if name, ok := remoteSectionName(line); ok {
				remote, exists := byName[name]
				if !exists {
					remote = &Remote{Name: name}
					byName[name] = remote
					order = append(order, name)
				}
				current = remote
			}
			continue
		}
		if current == nil {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = unquote(strings.TrimSpace(value))
		switch strings.TrimSpace(key) {
		case "url":
			current.URLs = append(current.URLs, value)
		case "pushurl":
			current.PushURL = value
		case "fetch":
			current.Fetch = value
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read git config: %w", err)
	}
	remotes := make([]Remote, 0, len(order))
	for _, name := range order {
		remote := byName[name]
		if len(remote.URLs) == 0 {
			continue
		}
		remote.URL = remote.URLs[0]
		remotes = append(remotes, *remote)
	}
	if len(remotes) == 0 {
		return nil, ErrNoRemotes
	}
	return &Config{
		Remotes:        remotes,
		RepositoryName: repositoryNameFromURL(remotes[0].URL),
	}, nil
}

func unquote(value string) string {
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		if unquoted, err := strconv.Unquote(value); err == nil {
			return unquoted
		}
	}
	return value
}

// LoadConfigFile parses the config file at filename.
func LoadConfigFile(filename string) (*Config, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("read git config %s: %w", filename, err)
	}
	cfg, err := ParseConfig(strings.NewReader(string(content)))
	if err != nil {
		return nil, fmt.Errorf("parse git config %s: %w", filename, err)
	}
	return cfg, nil
}

// LoadConfig loads the repository's config through the runner, so linked
// worktrees resolve to the shared git directory.
func LoadConfig(ctx context.Context, r Runner) (*Config, error) {
	configPath, err := r.GitPath(ctx, "config")
	if err != nil {
		return nil, err
	}
	return LoadConfigFile(configPath)
}

func remoteSectionName(line string) (string, bool) {
	const prefix = `[remote "`
	if !strings.HasPrefix(line, prefix) {
		return "", false
	}
	name, _, ok := strings.Cut(strings.TrimPrefix(line, prefix), `"]`)
	if !ok || name == "" {
		return "", false
	}
	return name, true
}

func repositoryNameFromURL(raw string) string {
	base := path.Base(strings.TrimSuffix(strings.TrimSuffix(raw, "/"), ".git"))
	if base == "." || base == "/" {
		return ""
	}
	return base
}
