package main

import "fmt"

func memory(args []string) error {
	branch, err := find(parse(flagSet("memory"), args, "a node")[0])
	if err != nil {
		return err
	}
	fmt.Printf("%s:~/.herdtree/memory/%s\n", branch.Machine, branch.ID)
	return nil
}
