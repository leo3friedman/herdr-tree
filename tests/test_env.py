"""The test environment itself: tests can't reach anything real."""
import json
import socket
import subprocess
import unittest
from pathlib import Path

from sandbox import REPO, Sandbox


class Environment(unittest.TestCase):
    def test_there_is_no_network(self):
        with self.assertRaises(OSError):
            socket.create_connection(("1.1.1.1", 443), timeout=2)

    def test_only_dockers_own_files_are_mounted(self):
        mounts = [line.split()[1] for line in Path("/proc/mounts").read_text().splitlines() if line.startswith("/dev/")]
        self.assertLessEqual(set(mounts), {"/etc/resolv.conf", "/etc/hostname", "/etc/hosts", "/usr/sbin/docker-init"})

    def test_each_sandbox_has_its_own_core(self):
        one, two = Sandbox(), Sandbox()
        self.addCleanup(one.close)
        self.addCleanup(two.close)
        one.hc("run", "--bg", "--name", "only-here", "sleep", "60")
        self.assertEqual(len(json.loads(one.hc("ls", "--json"))["terminals"]), 1)
        self.assertEqual(json.loads(two.hc("ls", "--json"))["terminals"], [])

    def test_the_sandbox_refuses_to_run_outside_a_container(self):
        done = subprocess.run(["python3", "-c", "import sandbox"], cwd=REPO / "tests/env", env={"PATH": "/usr/bin"},
                              capture_output=True, text=True)
        self.assertIn("tests/run", done.stderr)


if __name__ == "__main__":
    unittest.main()
