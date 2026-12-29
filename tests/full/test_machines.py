"""Branches on other machines."""
from sandbox import Machine, TreeTest


class Machines(TreeTest):
    def setUp(self):
        super().setUp()
        self.other = Machine(self.box)
        self.addCleanup(self.other.close)
        self.top = self.new("Billing")

    def new_there(self, title, *args, **kw):
        """Adds a branch on the other machine, as the agent of the top branch does."""
        return self.herdtree("new", "claude", title, "--cwd", "~", "--on", self.other.name, *args, agent=self.top, **kw)

    def new_from_there(self, title, parent):
        return self.other.herdtree(f"new claude '{title}' --cwd ~", agent=parent)

    def terminal(self, branch):
        """Its terminal, as this computer calls it."""
        return f"{self.other.name}/{self.other.saved()['nodes'][branch]['terminal']}"

    def reads(self, terminal, text):
        self.until(lambda: text in self.hc("read", terminal, "--lines", "200").replace("\n", ""))

    def test_each_machine_keeps_its_own_branches(self):
        branch = self.new_there("Exports", "--request", "add exports")
        self.reads(self.terminal(branch), f"folder: {self.other.home}")
        self.reads(self.terminal(branch), "asked: add exports")
        here, there = self.saved(), self.other.saved()
        self.assertEqual(here["nodes"][self.top]["children"], [{"id": branch, "title": "Exports", "machine": self.other.name}])
        self.assertNotIn(branch, here["nodes"])
        self.assertEqual((there["machine"], there["top"]), (self.other.name, []))
        self.assertEqual(there["nodes"][branch]["parent"], {"id": self.top, "machine": here["machine"]})
        self.assertEqual(self.herdtree("memory", branch), f"{self.other.name}:~/.herdtree/memory/{branch}")

    def test_the_parent_here_is_alerted_about_a_child_there(self):
        branch = self.new_there("Exports", "--request", "ASK me")
        self.shows(self.top, f"{self.terminal(branch)} is blocked")

    def test_an_agent_there_adds_a_branch_while_this_computer_is_off(self):
        exports = self.new_there("Exports")
        self.box.crash()
        tests = self.new_from_there("Tests", exports)
        self.assertEqual([line.split()[-3:-1] for line in self.other.herdtree("list").splitlines()],
                         [[self.other.name, exports], [self.other.name, tests]])
        self.assertEqual([line.split()[-2:] for line in self.herdtree("list").splitlines()],
                         [[self.top, "stopped"], [exports, "idle"], [tests, "idle"]])

    def test_you_can_open_and_delete_everything_from_here(self):
        exports = self.new_there("Exports")
        tests = self.new_from_there("Tests", exports)
        self.assertEqual(self.herdtree("open", tests), self.terminal(tests))
        self.assertIn("has children", self.herdtree("delete", exports, fails=True))
        docs = self.herdtree("new", "claude", "Docs", "--cwd", "~", "--under", exports)
        self.assertIn(docs, self.other.saved()["nodes"])
        for branch in (tests, docs, exports):
            self.herdtree("delete", branch)
        self.assertEqual(self.other.saved()["nodes"], {})
        self.assertEqual(self.node(self.top)["children"], [])

    def test_an_unreachable_machine_shows_as_one_row(self):
        exports = self.new_there("Exports")
        self.new_from_there("Tests", exports)
        self.other.disappear()
        self.assertEqual([line.split()[-2:] for line in self.herdtree("list").splitlines()[1:]], [[exports, "unreachable"]])
        self.herdtree("open", exports, fails=True)
        self.herdtree("delete", exports, fails=True)
        self.herdtree("delete", exports, "--force")
        self.assertEqual(self.node(self.top)["children"], [])

    def test_nothing_is_kept_if_it_cannot_be_made(self):
        self.assertIn("unknown machine", self.herdtree("new", "claude", "Exports", "--cwd", "~", "--on", "nowhere", fails=True))
        self.assertIn("no folder", self.herdtree("new", "claude", "Exports", "--cwd", "/nowhere", "--on", self.other.name, fails=True))
        self.assertEqual(len(self.saved()["top"]), 1)

    def test_top_branches_go_on_your_computer(self):
        self.new_there("Exports")
        self.assertIn("top branches go on your computer", self.other.herdtree("new claude Docs --cwd ~", fails=True))

    def test_after_both_machines_reboot(self):
        exports = self.new_there("Exports")
        tests = self.new_from_there("Tests", exports)
        before = self.herdtree("list")
        self.box.crash()
        self.other.crash()
        self.until(lambda: [line.split()[-1] for line in self.herdtree("list").splitlines()] == ["stopped"] * 3)
        for branch in (self.top, exports, tests):
            self.herdtree("open", branch)
        self.assertEqual([line.split()[:-1] for line in self.herdtree("list").splitlines()], [line.split()[:-1] for line in before.splitlines()])
        self.hc("send", self.terminal(tests), "ASK me")
        self.reads(self.terminal(exports), "is blocked")
