package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// AgentType is how to work with one kind of agent.
type AgentType struct {
	program string
	start   func(memory, request string) []string
}

var types = map[string]AgentType{"claude": claude}

// runAgent becomes the agent. This is what runs in a branch's terminal.
func runAgent(args []string) error {
	id, request := args[0], args[1]
	node, err := nodeHere(id)
	if err != nil {
		return err
	}
	herdtree, err := os.Executable()
	if err != nil {
		return err
	}
	os.Setenv("HERDTREE_NODE", id)
	os.Setenv("PATH", filepath.Dir(herdtree)+":"+os.Getenv("PATH"))
	command := agentCommand(id, node, request)
	program, err := exec.LookPath(command[0])
	if err != nil {
		return err
	}
	return syscall.Exec(program, command, os.Environ())
}

func agentCommand(id string, node *Node, request string) []string {
	kind, memory := types[node.Type], home("memory", id)
	return kind.start(memory, request)
}

func nodeHere(id string) (*Node, error) {
	tree, err := load()
	if err != nil {
		return nil, err
	}
	if tree.Nodes[id] == nil {
		return nil, fmt.Errorf("there is no branch %s", id)
	}
	return tree.Nodes[id], nil
}
