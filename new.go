package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Request is what a branch's own machine needs to make its node.
type Request struct {
	Child
	Parent   *Parent
	Type     string
	Folder   string
	Worktree bool
}

func newBranch(args []string) error {
	flags := flagSet("new")
	folder := flags.String("cwd", "", "")
	machine := flags.String("on", "", "")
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

	here, err := load()
	if err != nil {
		return err
	}
	if *parent != "" {
		if caller() != "" {
			return errors.New("agents can only add branches under themselves")
		}
		above, err := find(*parent)
		if err != nil {
			return err
		}
		if above.Machine != here.Machine {
			return doThere(above.Machine)
		}
	} else if *parent = caller(); *parent == "" && len(here.Top) == 0 && len(here.roots()) > 0 {
		return errors.New("top branches go on your computer; use --under here")
	}

	child := Child{ID: newID(), Title: title, Machine: *machine}
	if child.Machine == "" {
		child.Machine = here.Machine
	}
	branch := Request{Child: child, Type: kind, Folder: *folder, Worktree: *worktree}
	if *parent != "" {
		branch.Parent = &Parent{ID: *parent, Machine: here.Machine}
	}
	if err := addToParent(*parent, child); err != nil {
		return err
	}
	if err := makeNode(branch); err != nil {
		return errors.Join(err, removeFromParent(*parent, child.ID))
	}
	if _, err := start(child, *parent, *request); err != nil {
		return fmt.Errorf("added %s, but it didn't start: %w", child.ID, err)
	}
	fmt.Println(child.ID)
	return nil
}

func newID() string {
	id := make([]byte, 3)
	rand.Read(id)
	return hex.EncodeToString(id)
}

// doThere runs this same command on another machine.
func doThere(machine string) error {
	if err := copyTo(machine); err != nil {
		return err
	}
	out, err := on(machine, append([]string{"herdtree"}, os.Args[1:]...)...)
	fmt.Print(out)
	return err
}

func makeNode(branch Request) error {
	if err := copyTo(branch.Machine); err != nil {
		return err
	}
	text, err := json.Marshal(branch)
	if err != nil {
		return err
	}
	return ask(branch.Machine, "_add", string(text))
}

func add(args []string) error {
	var branch Request
	if err := json.Unmarshal([]byte(args[0]), &branch); err != nil {
		return err
	}
	folder, err := absolute(branch.Folder)
	if err != nil {
		return err
	}
	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		return fmt.Errorf("there is no folder %s on %s", folder, branch.Machine)
	}
	if _, err := exec.LookPath(types[branch.Type].program); err != nil {
		return fmt.Errorf("%s isn't installed on %s", branch.Type, branch.Machine)
	}
	if branch.Worktree {
		if folder, err = makeWorktree(folder, branch.Child); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(home("memory", branch.ID), 0o755); err != nil {
		return err
	}
	return change(func(tree *Tree) error {
		if len(tree.Nodes) == 0 {
			tree.Machine = branch.Machine
		}
		tree.Nodes[branch.ID] = &Node{
			Title:    branch.Title,
			Parent:   branch.Parent,
			Children: []Child{},
			Type:     branch.Type,
			Folder:   folder,
			Added:    time.Now().Format(time.DateOnly),
		}
		return nil
	})
}

func absolute(folder string) (string, error) {
	if folder == "~" || strings.HasPrefix(folder, "~/") {
		user, err := os.UserHomeDir()
		return filepath.Join(user, folder[1:]), err
	}
	return filepath.Abs(folder)
}
