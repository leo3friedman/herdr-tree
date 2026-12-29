"""Claude sessions."""
from sandbox import TreeTest


class Claude(TreeTest):
    def test_the_agent_is_told_about_itself_and_the_tree(self):
        branch = self.new("Billing")
        self.shows(branch, f"Your node ID is {branch} and your title is \"Billing\"")
        self.shows(branch, f"Your memory folder is {self.box.home}/.herdtree/memory/{branch}")
        self.shows(branch, "herdtree --help")
