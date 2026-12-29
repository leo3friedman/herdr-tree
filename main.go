// herdtree keeps a permanent tree of agent sessions. It decides what exists and who can change it; `hc` runs it.
//
// Branches are kept in ~/.herdtree: nodes.json has the records, and memory/<id>/ is a folder for each one's agent.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

const usage = `A permanent tree of agent sessions.

herdtree new <type> "title" --cwd <folder>   Add a branch under yours and start its agent. Prints its ID.
    <type>              the kind of agent: claude
    --cwd <folder>      the folder it works in
    --worktree          give it its own copy of the repo, with git worktree
    --request "text"    what to ask the agent
    --under <node>      a different parent; agents can't use this
herdtree open <node>       Get a branch running if it isn't. Prints its terminal.
herdtree delete <node>     End a branch's session and remove it. Leaves its folder and memory alone.
    --force             only drop it, and everything under it, from the tree
herdtree list              Show the tree with each branch's status.
herdtree memory <node>     Print which machine and folder a branch's memory is in.
`

func main() {
	if len(os.Args) < 2 {
		exitWithUsage()
	}
	if err := run(os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "herdtree:", err)
		os.Exit(1)
	}
}

func run(command string, args []string) error {
	switch command {
	case "-h", "--help", "help":
		fmt.Print(usage)
		return nil
	case "new":
		return newBranch(args)
	case "open":
		return open(args)
	case "delete":
		return deleteBranch(args)
	case "list":
		return list(args)
	case "memory":
		return memory(args)
	case "_run":
		return runAgent(args)
	case "_session":
		return startSession()
	}
	exitWithUsage()
	return nil
}

func exitWithUsage() {
	fmt.Fprint(os.Stderr, usage)
	os.Exit(2)
}

// parse returns the arguments that aren't flags, which may come before, between and after them.
func parse(flags *flag.FlagSet, args []string, names ...string) []string {
	flags.Usage = exitWithUsage
	var found []string
	for flags.Parse(args); flags.NArg() > 0; flags.Parse(args) {
		found = append(found, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if len(found) != len(names) {
		fmt.Fprintf(os.Stderr, "herdtree %s needs: %s\n\n", flags.Name(), strings.Join(names, ", "))
		exitWithUsage()
	}
	return found
}

func flagSet(command string) *flag.FlagSet {
	return flag.NewFlagSet(command, flag.ExitOnError)
}

// caller is the branch whose agent is calling, or "" if it's you.
func caller() string {
	return os.Getenv("HERDTREE_NODE")
}
