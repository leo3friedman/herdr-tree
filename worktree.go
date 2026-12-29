package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// makeWorktree copies the repo to <repo>.worktrees/<name>, on a new git branch with that name.
func makeWorktree(folder string, branch Child) (string, error) {
	git := func(args ...string) (string, error) {
		out, err := exec.Command("git", append([]string{"-C", folder}, args...)...).CombinedOutput()
		if err != nil {
			return "", errors.New(strings.TrimSpace(string(out)))
		}
		return strings.TrimSpace(string(out)), nil
	}
	repo, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	name := regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(branch.Title+" "+branch.ID), "-")
	name = strings.TrimPrefix(name, "-")
	worktree := filepath.Join(repo+".worktrees", name)
	_, err = git("worktree", "add", "-b", name, worktree)
	return worktree, err
}
