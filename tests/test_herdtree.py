"""The commands, on one machine."""
from concurrent.futures import ThreadPoolExecutor

from sandbox import TreeTest


class New(TreeTest):
    def test_the_agent_starts_in_its_folder_with_its_request(self):
        branch = self.new("Billing", "--request", "add exports")
        self.shows(branch, f"folder: {self.box.work}")
        self.shows(branch, "asked: add exports")

    def test_help_lists_the_commands(self):
        self.assertIn("herdtree new", self.herdtree("--help"))

    def test_what_is_saved(self):
        parent = self.new("Billing")
        child = self.new("Exports", "--under", parent)
        machine = self.saved()["machine"]
        self.assertEqual(self.saved()["top"], [{"id": parent, "title": "Billing", "machine": machine}])
        self.assertEqual(self.node(parent)["children"], [{"id": child, "title": "Exports", "machine": machine}])
        node = self.node(child)
        self.assertEqual((node["title"], node["type"], node["folder"]), ("Exports", "claude", str(self.box.work)))
        self.assertEqual(node["parent"], {"id": parent, "machine": machine})

    def test_an_agent_adds_under_itself(self):
        parent = self.new("Billing")
        child = self.new("Exports", agent=parent)
        self.assertEqual(self.node(child)["parent"]["id"], parent)
        self.assertIn("under themselves", self.new("Rounding", "--under", child, agent=parent, fails=True))

    def test_nothing_is_kept_if_it_cannot_be_made(self):
        self.new("Docs")
        self.herdtree("new", "claude", "Billing", "--cwd", "/nowhere", fails=True)
        (self.box.home / "bin/claude").unlink()
        self.assertIn("isn't installed", self.new(fails=True))
        self.assertEqual((len(self.saved()["top"]), len(self.saved()["nodes"])), (1, 1))

    def test_a_worktree_is_its_own_copy_of_the_repo(self):
        self.assertIn("not a git repository", self.new("Billing", "--worktree", fails=True))
        git = ("git", "-c", "user.name=test", "-c", "user.email=test@example.com")
        self.box.command("git", "init", "-q")
        self.box.command(*git, "commit", "-q", "--allow-empty", "-m", "First")
        branch = self.new("Add CSV export!", "--worktree")
        folder = f"{self.box.work}.worktrees/add-csv-export-{branch}"
        self.assertEqual(self.node(branch)["folder"], folder)
        self.assertEqual(self.box.command("git", "-C", folder, "branch", "--show-current"), f"add-csv-export-{branch}")

    def test_the_type_has_no_default(self):
        self.herdtree("new", "Billing", "--cwd", ".", fails=True)


class Open(TreeTest):
    def test_a_running_branch_stays_as_it_is(self):
        branch = self.new()
        terminal = self.node(branch)["terminal"]
        self.assertEqual(self.herdtree("open", branch), terminal)
        self.assertEqual(self.node(branch)["terminal"], terminal)

    def test_a_stopped_branch_runs_again(self):
        branch = self.new()
        self.end(branch)
        self.assertEqual(self.status(branch), "stopped")
        self.assertEqual(self.herdtree("open", branch), self.node(branch)["terminal"])
        self.until(lambda: self.status(branch) == "idle")

    def test_opening_twice_at_once_starts_one_agent(self):
        branch = self.new()
        self.end(branch)
        with ThreadPoolExecutor() as pool:
            terminals = set(pool.map(lambda _: self.herdtree("open", branch), range(4)))
        self.assertEqual(len(terminals), 1)

    def test_agents_open_only_their_children(self):
        top = self.new("Billing")
        child = self.new("Exports", "--under", top)
        grandchild = self.new("Tests", "--under", child)
        self.herdtree("open", child, agent=top)
        self.assertIn("direct children", self.herdtree("open", grandchild, agent=top, fails=True))


class Delete(TreeTest):
    def test_it_ends_the_session_and_keeps_the_folder_and_memory(self):
        branch = self.new()
        terminal = self.node(branch)["terminal"]
        self.herdtree("delete", branch)
        self.assertEqual((self.saved()["top"], self.saved()["nodes"]), ([], {}))
        self.assertNotIn(f'"{terminal}"', self.hc("ls", "--json"))
        self.assertTrue(self.box.work.exists())
        self.assertTrue((self.box.home / ".herdtree/memory" / branch).exists())

    def test_children_block_it_unless_forced(self):
        parent = self.new("Billing")
        self.new("Exports", "--under", parent)
        self.assertIn("has children", self.herdtree("delete", parent, fails=True))
        self.assertEqual(self.titles(), ["Billing", "└─ Exports"])
        self.herdtree("delete", parent, "--force")
        self.assertEqual(self.titles(), [])

    def test_agents_delete_only_their_children(self):
        top = self.new("Billing")
        child = self.new("Exports", "--under", top)
        self.assertIn("direct children", self.herdtree("delete", top, agent=child, fails=True))
        self.herdtree("delete", child, agent=top)


class List(TreeTest):
    def test_it_draws_the_tree(self):
        billing = self.new("Billing")
        exports = self.new("Add CSV export", "--under", billing)
        self.new("Write tests", "--under", exports)
        self.new("Fix rounding bug", "--under", billing)
        self.new("Docs")
        self.assertEqual(self.titles(), ["Billing", "├─ Add CSV export", "│  └─ Write tests", "└─ Fix rounding bug", "Docs"])

    def test_statuses(self):
        for request, status in ("WORK", "working"), ("ASK me", "blocked"), ("be quick", "done"):
            branch = self.new("Billing", "--request", request)
            self.until(lambda: self.status(branch) == status)

    def test_done_becomes_idle_once_you_look(self):
        branch = self.new("Billing", "--request", "be quick")
        self.until(lambda: self.status(branch) == "done")
        self.hc("label", self.node(branch)["terminal"], "herdr.seen=1")  # what the Herdr app does
        self.assertEqual(self.status(branch), "idle")


class Parents(TreeTest):
    def test_a_parent_is_alerted_when_its_child_is_blocked_or_ends(self):
        parent = self.new("Billing")
        child = self.new("Exports", "--under", parent, "--request", "ASK me")  # added by you, not by the parent
        self.shows(parent, f"{self.node(child)['terminal']} is blocked")
        self.end(child)
        self.shows(parent, f"{self.node(child)['terminal']} exited")

    def test_children_keep_running_when_their_parent_ends(self):
        parent = self.new("Billing")
        child = self.new("Exports", "--under", parent)
        self.end(parent)
        self.assertEqual((self.status(parent), self.status(child)), ("stopped", "idle"))


class Memory(TreeTest):
    def test_it_prints_the_machine_and_folder(self):
        branch = self.new()
        self.assertEqual(self.herdtree("memory", branch), f"{self.saved()['machine']}:~/.herdtree/memory/{branch}")
