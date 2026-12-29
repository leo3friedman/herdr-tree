"""Claude sessions: what the agent is told, and how its conversation comes back."""
from sandbox import TreeTest


class Claude(TreeTest):
    def talk(self, branch, text):
        self.hc("send", self.node(branch)["terminal"], text)
        self.shows(branch, f"asked: {text}")

    def reopen(self, branch):
        self.end(branch)
        self.herdtree("open", branch)

    def forget(self):
        """Deletes the saved conversations, as Claude Code does after 30 days."""
        for transcript in self.box.home.glob(".claude/**/*.jsonl"):
            transcript.unlink()

    def test_the_agent_is_told_about_itself_and_the_tree(self):
        branch = self.new("Billing")
        self.shows(branch, f"Your node ID is {branch} and your title is \"Billing\"")
        self.shows(branch, f"Your memory folder is {self.box.home}/.herdtree/memory/{branch}")
        self.shows(branch, "herdtree --help")

    def test_it_comes_back_with_its_conversation(self):
        branch = self.new("Billing", "--request", "remember the milk")
        self.shows(branch, "asked: remember the milk")
        self.reopen(branch)
        self.shows(branch, "resumed: asked: remember the milk")

    def test_after_clear_the_new_conversation_comes_back(self):
        branch = self.new("Billing", "--request", "old topic")
        self.shows(branch, "asked: old topic")
        before = self.node(branch)["conversation"]
        self.hc("send", self.node(branch)["terminal"], "/clear")
        self.until(lambda: self.node(branch)["conversation"] != before)
        self.talk(branch, "new topic")
        self.reopen(branch)
        self.shows(branch, "resumed: asked: new topic")

    def test_a_lost_conversation_starts_fresh_from_memory(self):
        branch = self.new("Billing", "--request", "remember the milk")
        self.shows(branch, "asked: remember the milk")
        (self.box.home / ".herdtree/memory" / branch / "notes.md").write_text("milk")
        self.forget()
        self.reopen(branch)
        self.shows(branch, "asked: Your earlier conversation is gone. Read your memory folder")

    def test_with_no_memory_it_starts_without_a_request(self):
        branch = self.new("Billing")
        self.reopen(branch)
        self.until(lambda: self.status(branch) == "idle")
        self.assertNotIn("asked:", self.screen(branch))


class Exit(TreeTest):
    def setUp(self):
        super().setUp()
        self.parent = self.new("Billing")
        self.child = self.new("Exports", "--under", self.parent, "--request", "remember the milk")
        self.shows(self.child, "asked: remember the milk")

    def exit(self, branch):
        self.hc("send", self.node(branch)["terminal"], "/exit")
        self.shows(branch, "The agent has ended")

    def test_its_terminal_stays_and_it_resumes_there(self):
        terminal = self.node(self.child)["terminal"]
        self.exit(self.child)
        self.assertEqual(self.status(self.child), "stopped")
        self.assertEqual(self.herdtree("open", self.child), terminal)
        self.shows(self.child, "resumed: asked: remember the milk")
        self.assertNotEqual(self.status(self.child), "stopped")

    def test_typing_r_brings_it_back_too(self):
        self.exit(self.child)
        self.hc("keys", self.node(self.child)["terminal"], "r", "enter")
        self.shows(self.child, "resumed: asked: remember the milk")
        self.assertNotEqual(self.status(self.child), "stopped")

    def test_its_parent_is_told(self):
        self.exit(self.child)
        self.shows(self.parent, f"Exports ({self.child}) has ended")

    def test_alerts_do_not_wake_a_parent_but_reach_it_again_afterwards(self):
        self.exit(self.parent)
        self.exit(self.child)
        self.shows(self.parent, f"Exports ({self.child}) has ended")
        self.assertEqual(self.status(self.parent), "stopped")
        self.herdtree("open", self.parent)
        self.herdtree("open", self.child)
        self.shows(self.child, "resumed")
        self.hc("send", self.node(self.child)["terminal"], "ASK me")
        self.shows(self.parent, f"asked: <hc>{self.node(self.child)['terminal']} is blocked")
