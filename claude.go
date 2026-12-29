package main

import (
	"os"
	"path/filepath"
	"strings"
)

var claude = AgentType{
	program: "claude",
	start: func(memory, request string) []string {
		if request == "" {
			return claudeCommand(memory)
		}
		return append(claudeCommand(memory), "--", request)
	},
	resume: func(memory, conversation string) []string {
		return append(claudeCommand(memory), "--resume", conversation)
	},
	canResume: func(conversation string) bool {
		config := os.Getenv("CLAUDE_CONFIG_DIR")
		if config == "" {
			user, _ := os.UserHomeDir()
			config = filepath.Join(user, ".claude")
		}
		found, _ := filepath.Glob(filepath.Join(config, "projects", "*", conversation+".jsonl"))
		return len(found) > 0
	},
}

// These settings are for this session only. The hook also runs after /clear, which starts a new conversation. The
// permission lets the agent take notes without asking you.
const claudeSettings = `{
  "hooks": {"SessionStart": [{"hooks": [{"type": "command", "command": "herdtree _session"}]}]},
  "permissions": {"allow": ["Edit(/MEMORY/**)"]}
}`

func claudeCommand(memory string) []string {
	return []string{"claude", "--add-dir", memory, "--settings", strings.Replace(claudeSettings, "MEMORY", memory, 1)}
}
