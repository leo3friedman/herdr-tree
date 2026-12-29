package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Tree is what's in nodes.json: this machine's part of the tree.
type Tree struct {
	Machine string           `json:"machine"`
	Top     []Child          `json:"top"`
	Nodes   map[string]*Node `json:"nodes"`
}

type Node struct {
	Title    string  `json:"title"`
	Parent   *Parent `json:"parent"`
	Children []Child `json:"children"`
	Type     string  `json:"type"`
	Folder   string  `json:"folder"`
	Terminal string  `json:"terminal"`
	Added    string  `json:"added"`
}

type Child struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Machine string `json:"machine"`
}

type Parent struct {
	ID      string `json:"id"`
	Machine string `json:"machine"`
}

// home is a path in ~/.herdtree.
func home(path ...string) string {
	user, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	return filepath.Join(append([]string{user, ".herdtree"}, path...)...)
}

func load() (*Tree, error) {
	text, err := os.ReadFile(home("nodes.json"))
	if errors.Is(err, fs.ErrNotExist) {
		name, err := os.Hostname()
		name, _, _ = strings.Cut(name, ".")
		return &Tree{Machine: name, Top: []Child{}, Nodes: map[string]*Node{}}, err
	}
	if err != nil {
		return nil, err
	}
	tree := &Tree{}
	return tree, json.Unmarshal(text, tree)
}

// change lets edit change the tree, and saves it unless that fails. One change at a time.
func change(edit func(*Tree) error) error {
	unlock, err := lock(home())
	if err != nil {
		return err
	}
	defer unlock()
	tree, err := load()
	if err != nil {
		return err
	}
	if err := edit(tree); err != nil {
		return err
	}
	var text bytes.Buffer
	encoder := json.NewEncoder(&text)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(tree); err != nil {
		return err
	}
	return replaceFile(home("nodes.json"), text.Bytes())
}

// replaceFile makes sure that nobody ever reads half a file, also after a power cut.
func replaceFile(path string, text []byte) error {
	file, err := os.Create(path + ".new")
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := file.Write(text); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// lock waits until nobody else has locked this folder.
func lock(folder string) (unlock func(), err error) {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	file, err := os.Open(folder)
	if err != nil {
		return nil, err
	}
	return func() { file.Close() }, syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
}

// siblings is the list that a child of this parent goes in.
func (tree *Tree) siblings(parent string) (*[]Child, error) {
	if parent == "" {
		return &tree.Top, nil
	}
	node := tree.Nodes[parent]
	if node == nil {
		return nil, fmt.Errorf("there is no branch %s", parent)
	}
	return &node.Children, nil
}

func addToParent(parent string, child Child) error {
	return change(func(tree *Tree) error {
		siblings, err := tree.siblings(parent)
		if err != nil {
			return err
		}
		*siblings = append(*siblings, child)
		return nil
	})
}

func removeFromParent(parent, id string) error {
	return change(func(tree *Tree) error {
		siblings, err := tree.siblings(parent)
		if err != nil {
			return err
		}
		kept := []Child{}
		for _, child := range *siblings {
			if child.ID != id {
				kept = append(kept, child)
			}
		}
		*siblings = kept
		return nil
	})
}
