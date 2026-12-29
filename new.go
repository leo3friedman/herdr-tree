package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func newBranch(args []string) error {
	flags := flagSet("new")
	folder := flags.String("cwd", "", "")
	worktree := flags.Bool("worktree", false, "")
	request := flags.String("request", "", "")
	parent := flags.String("under", "", "")
	found := parse(flags, args, "a type", "a title")
	kind, title := found[0], found[1]
	if types[kind].program == "" {
		return fmt.Errorf("there is no type %q", kind)
	}
	if *folder == "" {
		return errors.New("--cwd is missing: the folder it works in")
	}

	if caller() != "" {
		if *parent != "" {
			return errors.New("agents can only add branches under themselves")
		}
		*parent = caller()
	}
	id := newID()
	if err := add(id, title, kind, *folder, *parent, *worktree); err != nil {
		return err
	}
	if _, err := start(id, *request); err != nil {
		return fmt.Errorf("added %s, but it didn't start: %w", id, err)
	}
	fmt.Println(id)
	return nil
}

func add(id, title, kind, folder, parent string, worktree bool) error {
	folder, err := absolute(folder)
	if err != nil {
		return err
	}
	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		return fmt.Errorf("there is no folder %s", folder)
	}
	if _, err := exec.LookPath(types[kind].program); err != nil {
		return fmt.Errorf("%s isn't installed", kind)
	}
	return change(func(tree *Tree) error {
		siblings, err := tree.siblings(parent)
		if err != nil {
			return err
		}
		if worktree {
			if folder, err = makeWorktree(folder, title, id); err != nil {
				return err
			}
		}
		if err := os.MkdirAll(home("memory", id), 0o755); err != nil {
			return err
		}
		node := &Node{Title: title, Children: []Child{}, Type: kind, Folder: folder, Added: time.Now().Format(time.DateOnly)}
		if parent != "" {
			node.Parent = &Parent{ID: parent, Machine: tree.Machine}
		}
		*siblings = append(*siblings, Child{ID: id, Title: title, Machine: tree.Machine})
		tree.Nodes[id] = node
		return nil
	})
}

func newID() string {
	id := make([]byte, 3)
	rand.Read(id)
	return hex.EncodeToString(id)
}

func absolute(folder string) (string, error) {
	if folder == "~" || strings.HasPrefix(folder, "~/") {
		user, err := os.UserHomeDir()
		return filepath.Join(user, folder[1:]), err
	}
	return filepath.Abs(folder)
}
