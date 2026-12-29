"""Claude sessions: what the agent is told, and how its conversation comes back."""
from sandbox import TreeTest


class Claude(TreeTest):
    def talk(self, branch, text):
        self.hc("send", self.node(branch)["terminal"], text)
        self.shows(branch, f"asked: {text}")

    def reopen(self, branch):
        self.end(branch)
        self.herdtree("open", branch)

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
