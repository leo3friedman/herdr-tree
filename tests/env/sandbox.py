"""A home folder and Herdr core for each test, so tests can't affect each other."""
import contextlib
import json
import os
import secrets
import shutil
import signal
import subprocess
import tempfile
import time
import unittest
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]


class Sandbox:
    def __init__(self):
        # Short path: Unix socket paths are limited to about 100 characters.
        self.home = Path(tempfile.mkdtemp(prefix="tree-", dir="/tmp"))
        self.work = self.home / "work"
        for folder in (self.work, self.home / "bin"):
            folder.mkdir()
        (self.home / "run").mkdir(mode=0o700)
        shutil.copy(REPO / "tests/env/fake-claude", self.home / "bin/claude")
        (self.home / ".herdtree").mkdir()
        (self.home / ".herdtree/bin").symlink_to(REPO / "bin")  # as install does
        self.env = {
            "HOME": str(self.home),
            "PATH": f"{self.home}/bin:{os.environ['PATH']}",
            "LANG": "C.UTF-8",
            "XDG_RUNTIME_DIR": str(self.home / "run"),
        }

    def close(self):
        if (self.home / "run/herdr-core").exists():
            for terminal in json.loads(self.hc("ls", "--json"))["terminals"]:
                self.hc("kill", terminal["address"])
            self.hc("server", "stop")
        shutil.rmtree(self.home, ignore_errors=True)

    def crash(self):
        """Kills this computer's Herdr core at once, with everything it runs, as a power cut does."""
        for environ in Path("/proc").glob("[0-9]*/environ"):
            with contextlib.suppress(OSError):  # it ended, or belongs to another machine
                if f"HOME={self.home}\0".encode() in environ.read_bytes() and b"herdr-core" in (environ.parent / "cmdline").read_bytes():
                    os.kill(int(environ.parent.name), signal.SIGKILL)

    def command(self, *argv, fails=False, **env):
        """Runs a command. Returns what it printed, or its error if it should fail."""
        done = subprocess.run(argv, env=self.env | env, cwd=self.work, capture_output=True, text=True, timeout=60)
        if (done.returncode != 0) != fails:
            raise AssertionError(f"{argv} exited {done.returncode}\n{done.stdout}{done.stderr}")
        return (done.stderr if fails else done.stdout).strip()

    def hc(self, *args):
        return self.command("hc", *args)

    def herdtree(self, *args, agent=None, **kw):
        """Runs the command as you, or as the agent of a branch."""
        return self.command(str(REPO / "bin/herdtree"), *args, **kw, **({"HERDTREE_NODE": agent} if agent else {}))


class Machine:
    """Another machine: another user in the container, reached over real SSH."""
    def __init__(self, box):
        # Fails if another test started it, which is fine. By default it blocks everyone after a few failed logins.
        subprocess.run(["/usr/sbin/sshd", "-o", "PerSourcePenalties=no"], capture_output=True)
        self.name = "box-" + secrets.token_hex(2)
        self.home = Path("/home") / self.name
        box.command("flock", "/tmp/users", "useradd", "-m", "-s", "/bin/bash", self.name)
        for folder in (".ssh", "bin"):
            box.command("install", "-d", "-o", self.name, "-m", "700", str(self.home / folder))
        box.command("install", "-o", self.name, "-m", "600", "/root/.ssh/id_ed25519.pub", str(self.home / ".ssh/authorized_keys"))
        box.command("install", "-o", self.name, str(REPO / "tests/env/fake-claude"), str(self.home / "bin/claude"))
        box.command("hc", "machine", "add", "--name", self.name, f"{self.name}@localhost")

    def close(self):
        self.crash()
        subprocess.run(["flock", "/tmp/users", "userdel", "-rf", self.name], capture_output=True)

    def crash(self):
        subprocess.run(["pkill", "-KILL", "-u", self.name])

    def disappear(self):
        subprocess.run(["usermod", "-e", "1", self.name], check=True)  # no more logins
        self.crash()

    def command(self, command, agent=None, fails=False):
        """Runs a command there, as someone logged in there or as the agent of a branch."""
        done = subprocess.run(["runuser", "-l", self.name, "-c", (f"HERDTREE_NODE={agent} " if agent else "") + command],
                              capture_output=True, text=True, timeout=60)
        if (done.returncode != 0) != fails:
            raise AssertionError(f"{command} exited {done.returncode}\n{done.stdout}{done.stderr}")
        return (done.stderr if fails else done.stdout).strip()

    def herdtree(self, command, **kw):
        return self.command(f"~/.herdtree/bin/herdtree {command}", **kw)

    def saved(self):
        return json.loads((self.home / ".herdtree/nodes.json").read_text())


class TreeTest(unittest.TestCase):
    def setUp(self):
        self.box = Sandbox()
        self.addCleanup(self.box.close)
        self.herdtree, self.hc = self.box.herdtree, self.box.hc

    def new(self, title="Billing", *args, **kw):
        return self.herdtree("new", "claude", title, "--cwd", str(self.box.work), *args, **kw)

    def saved(self):
        return json.loads((self.box.home / ".herdtree/nodes.json").read_text())

    def node(self, branch):
        return self.saved()["nodes"][branch]

    def status(self, branch):
        line = next(line for line in self.herdtree("list").splitlines() if branch in line)
        return line.split()[-1]

    def titles(self):
        """The first column of the list."""
        return [line[:line.index(self.saved()["machine"])].rstrip() for line in self.herdtree("list").splitlines()]

    def screen(self, branch):
        return self.hc("read", self.node(branch)["terminal"], "--lines", "200").replace("\n", "")

    def shows(self, branch, text):
        self.until(lambda: text in self.screen(branch))

    def end(self, branch):
        """Ends its session, as closing its tab does."""
        self.hc("kill", self.node(branch)["terminal"])

    @staticmethod
    def until(check, seconds=15):
        end = time.time() + seconds
        while time.time() < end:
            if check():
                return
            time.sleep(0.1)
        raise AssertionError("timed out waiting")
