"""The sidebar in the real Herdr app."""
from desktop import Desktop
from sandbox import REPO, Machine, TreeTest


class Sidebar(TreeTest):
    def setUp(self):
        super().setUp()
        self.app = Desktop(self.box)
        self.addCleanup(self.app.close)
        self.box.command(str(REPO / "install"))
        self.app.shows("Empty")

    def showing(self, terminal):
        self.until(lambda: f'"{terminal}"' in self.app.herdr("status"))

    def test_changes_show_up_by_themselves(self):
        top = self.new("Billing")
        exports = self.new("Exports", "--under", top)
        self.new("Rounding", "--under", top, "--request", "ASK me")
        self.app.shows("Billing", "your computer", "Exports", "Rounding", "blocked")
        self.herdtree("delete", exports)
        self.until(lambda: "Exports" not in self.app.text())
        self.app.shows("Billing", "Rounding")

    def test_clicking_shows_a_branch_and_restarts_it_if_needed(self):
        billing, rounding = self.new("Billing"), self.new("Rounding")
        self.app.shows("Billing", "Rounding")
        for branch, title in ((billing, "Billing"), (rounding, "Rounding")):
            self.app.click(title)
            self.showing(self.node(branch)["terminal"])
        before = self.node(billing)["terminal"]
        self.end(billing)
        self.app.shows("Billing", "stopped")
        self.app.click("Billing")
        self.until(lambda: self.node(billing)["terminal"] != before)
        self.showing(self.node(billing)["terminal"])

    def test_branches_on_another_machine(self):
        other = Machine(self.box)
        self.addCleanup(other.close)
        top = self.new("Billing")
        exports = self.herdtree("new", "claude", "Exports", "--cwd", "~", "--on", other.name, "--under", top, "--request", "ASK me")
        other.herdtree("new claude Invoices --cwd ~", agent=exports)
        self.app.shows("Billing", "Exports", "blocked", "Invoices")
        self.app.click("Exports")
        self.showing(f"{other.name}/{other.saved()['nodes'][exports]['terminal']}")
        other.disappear()
        self.app.shows("Billing", "Exports", "unreachable")
        self.until(lambda: "Invoices" not in self.app.text())

    def test_after_a_reboot(self):
        top = self.new("Billing")
        self.new("Exports", "--under", top)
        self.app.shows("Billing", "Exports")
        self.app.stop()
        self.box.crash()
        self.app.start()
        self.app.shows("Billing", "stopped", "Exports", "stopped")
        self.app.click("Billing")
        self.until(lambda: self.status(top) != "stopped")
