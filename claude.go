package main

var claude = AgentType{
	program: "claude",
	start: func(memory, request string) []string {
		if request == "" {
			return claudeCommand(memory)
		}
		return append(claudeCommand(memory), "--", request)
	},
}

func claudeCommand(memory string) []string {
	return []string{"claude", "--add-dir", memory}
}
