package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
)

// AgentType is how to work with one kind of agent. It must run `herdtree _session` whenever a session starts, with
// the conversation as "session_id" in JSON on stdin, and show the agent what that prints.
type AgentType struct {
	program   string
	start     func(memory, request string) []string
	resume    func(memory, conversation string) []string
	canResume func(conversation string) bool
}

var types = map[string]AgentType{"claude": claude}

const fromMemory = "Your earlier conversation is gone. Read your memory folder and carry on from there."

const briefing = `You are a branch in an agent tree. Your node ID is %s and your title is "%s".

Your memory folder is %s. It outlasts this conversation, so keep there whatever a future agent would need to take over, such as your request, your decisions and what you asked each child to do.

Use "herdtree" to run agents of your own, as branches under you. See "herdtree --help".
- To see how a child is doing, look at its folder, commits and memory.
- To message it, use: hc send <terminal> "message", with the terminal that "herdtree open <node>" prints.
- Herdr tells you when a child is blocked or ends. To wait until one finishes its turn, use: hc wait --children any
`

// runAgent is what runs in a branch's terminal. It stays when the agent ends, so that the agent can come back in the
// same terminal and keep getting alerts about its children. It isn't a shell, because Herdr types alerts into it, and
// a shell would run them.
func runAgent(args []string) error {
	id, request := args[0], args[1]
	terminal := os.Getenv("HC_TERMINAL_ID")
	os.Setenv("HERDTREE_NODE", id)
	herdtree, err := os.Executable()
	if err != nil {
		return err
	}
	os.Setenv("PATH", filepath.Dir(herdtree)+":"+os.Getenv("PATH"))
	signal.Notify(make(chan os.Signal, 1), os.Interrupt) // Ctrl+C is for the agent
	settings, err := stty("-g")
	if err != nil {
		return err
	}
	for {
		if _, err := hc("label", terminal, "herdtree.agent=running"); err != nil {
			return err
		}
		node, err := nodeHere(id)
		if err != nil {
			return err
		}
		command := agentCommand(id, node, request)
		agent := exec.Command(command[0], command[1:]...)
		agent.Stdin, agent.Stdout, agent.Stderr = os.Stdin, os.Stdout, os.Stderr
		if err := agent.Run(); err != nil {
			fmt.Println(err)
		}
		request = ""
		stty(settings)
		fmt.Println("\nThe agent has ended. To bring it back, open its branch again, or type r and press Enter.")
		if _, err := hc("label", terminal, "herdtree.agent="); err != nil {
			return err
		}
		tellParent(terminal, fmt.Sprintf("%s (%s) has ended", node.Title, id))
		input := bufio.NewReader(os.Stdin)
		for line := ""; line != "r\n"; {
			if line, err = input.ReadString('\n'); err != nil {
				return nil
			}
		}
	}
}

// bringBack answers the question above.
func bringBack(terminal string) error {
	if _, err := hc("label", terminal, "herdtree.agent=running"); err != nil {
		return err
	}
	_, err := hc("keys", terminal, "ctrl+u", "r", "enter")
	return err
}

func agentCommand(id string, node *Node, request string) []string {
	kind, memory := types[node.Type], home("memory", id)
	if node.Conversation != "" && kind.canResume(node.Conversation) {
		return kind.resume(memory, node.Conversation)
	}
	if notes, _ := os.ReadDir(memory); len(notes) > 0 {
		return kind.start(memory, fromMemory)
	}
	return kind.start(memory, request)
}

func tellParent(terminal, message string) {
	found, err := getTerminal(terminal)
	if err == nil && found.Parent != "" {
		exec.Command("hc", "send", found.Parent, message).Start() // not waiting for it, as it may be busy
	}
}

// startSession notes an agent's conversation, and tells the agent about the tree.
func startSession() error {
	var session struct {
		ID string `json:"session_id"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&session); err != nil {
		return err
	}
	return change(func(tree *Tree) error {
		node := tree.Nodes[caller()]
		if node == nil {
			return fmt.Errorf("there is no branch %s", caller())
		}
		node.Conversation = session.ID
		fmt.Printf(briefing, caller(), node.Title, home("memory", caller()))
		return nil
	})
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

func stty(args ...string) (string, error) {
	command := exec.Command("stty", args...)
	command.Stdin = os.Stdin
	out, err := command.Output()
	return strings.TrimSpace(string(out)), err
}
