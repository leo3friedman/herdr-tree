// Draws the tree. It keeps no copy: every few seconds it reads nodes.json on each machine, starting from this
// computer's top branches. Statuses come live from Herdr. Clicking a branch runs `herdtree open` and shows its terminal.
import { View, div, svg } from "gpui-kit";
import { h_flex, v_flex } from "gpui-base";
import { agents, checking, exec, focused, hc, home, panes, readTextFile, run, spaces, terminals, theme } from "herdr";

const HERDTREE = () => `${home()}/.herdtree/bin/herdtree`;

async function readNodes(machine) {
  const folder = machine ? "" : `${home()}/`;  // elsewhere, paths start at that machine's home
  const text = await readTextFile(`${folder}.herdtree/nodes.json`, { on: machine });
  return text ? JSON.parse(text) : { top: [], nodes: {} };
}

// Every branch as a row, from the top down. What is under an unreachable machine's branch is unknown, so it's left out.
async function readTree() {
  const here = await readNodes(null);
  const machines = { [here.machine]: Promise.resolve(here.nodes) };
  const nodesOn = machine => machines[machine] ??= readNodes(machine).then(file => file.nodes, () => null);
  const rows = [];
  const add = async (entries, depth) => {
    for (const { id, title, machine } of entries) {
      const nodes = await nodesOn(machine);
      const node = nodes?.[id];
      const local = machine === here.machine;
      const address = node?.terminal && (local ? node.terminal : `${machine}/${node.terminal}`);
      rows.push({ id, title, depth, address, machine: local ? "your computer" : machine, unreachable: !nodes });
      if (node) await add(node.children, depth + 1);
    }
  };
  await add(here.top, 0);
  return rows;
}

export default class Herdtree extends View {
  init(_props, cx) {
    this.rows = [];
    if (checking()) return;
    this.read(cx);
    cx.timer.every(3000, cx => this.read(cx));
  }

  read(cx) {
    if (this.reading) return;
    this.reading = true;
    cx.spawn(async cx => {
      try {
        this.rows = await readTree();
        this.error = null;
      } catch (error) {
        this.error = String(error);
      }
      this.reading = false;
      cx.notify();
    });
  }

  open(row, cx) {
    cx.spawn(async cx => {
      const done = await exec(HERDTREE(), ["open", row.id], { timeout: 60000 });
      this.error = done.code ? done.stderr.trim() : null;
      if (!done.code) this.opened = done.stdout.trim();
      this.read(cx);
      cx.notify();
    });
  }

  // Herdr gives a new terminal its tab a moment later, so this waits for it.
  focusOpened() {
    if (!panes().some(pane => pane.terminal === this.opened)) return;
    run("pane.focus", { terminal: this.opened });
    this.opened = null;
  }

  // Terminals appear in Herdr as tabs named 1, 2, 3. This gives them their branch's title.
  nameTabs() {
    for (const space of spaces()) for (const tab of space.tabs) {
      const row = this.rows.find(row => tab.id === row.id || tab.id.endsWith(`/${row.id}`));
      if (row && tab.name !== row.title) run("tab.rename", { id: tab.id, name: row.title });
      if (row && !space.named) run("space.rename", { id: space.id, name: "Tree" });
    }
  }

  // Herdr restarts what it shows after a crash, all at once. Branches come back when you open them instead.
  stopRestarts() {
    const ours = new Set(this.rows.map(row => row.address));
    for (const terminal of terminals()) if (terminal.keep && ours.has(terminal.address)) hc(["keep", terminal.address, "--off"]);
  }

  status(row) {
    if (row.unreachable) return "unreachable";
    const terminal = terminals().find(t => t.address === row.address && t.state === "live");
    if (!terminal) return "stopped";
    const status = agents().find(a => a.address === row.address)?.status ?? terminal.status;
    return status === "error" ? "blocked" : status ?? "idle";
  }

  row(row, t) {
    const status = this.status(row);
    const dimmed = status === "stopped" || status === "unreachable";
    const mark = status === "working"
      ? svg("mods/workspace-chrome/spinner.svg").size(12).text_color(t.working).spin(900)
      : div().size(7).rounded_full().bg(t[status] ?? t.dim);
    return h_flex().id(`branch-${row.id}`).w_full().h(28).pl(8 + row.depth * 14).pr(8).gap(7).items_center().rounded(6)
      .when(focused()?.terminal === row.address, el => el.bg(t.selected))
      .hover(el => el.bg(t.hover))
      .on_click((_event, cx) => this.open(row, cx))
      .child(h_flex().w(14).flex_none().justify_center().child(mark))
      .child(div().flex_1().min_w(0).truncate().text_color(dimmed ? t.dim : t.foreground).child(row.title))
      .child(div().flex_none().text_size(11).text_color(t.dim).child(row.machine))
      .child(div().flex_none().text_size(11).text_color(status === "blocked" ? t.blocked : t.dim).child(status));
  }

  render() {
    const t = theme();
    this.focusOpened();
    this.nameTabs();
    this.stopRestarts();
    return v_flex().id("herdtree").size_full().bg(t.chrome).p(8).gap(1).text_size(13).overflow_y_scroll()
      .child(div().px(8).py(6).text_size(11.5).text_color(t.muted).child("Tree"))
      .when(Boolean(this.error), el => el.child(div().px(8).text_color(t.blocked).child(this.error)))
      .when(!this.rows.length, el => el.child(div().px(8).text_color(t.dim).child("Empty. Add a branch with: herdtree new")))
      .children(this.rows.map(row => this.row(row, t)));
  }
}
