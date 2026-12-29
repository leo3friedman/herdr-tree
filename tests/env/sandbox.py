"""A throwaway home folder and Herdr core, so tests never touch live sessions or trees."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import time
import uuid
from pathlib import Path

if not os.environ.get("TREE_TEST_CONTAINER"):
    sys.exit("These tests only run in a container: use tests/run")

REPO = Path(__file__).resolve().parents[2]


class Sandbox:
    def __init__(self):
        # Short path: Unix socket paths are limited to about 100 characters.
        self.home = Path(tempfile.mkdtemp(prefix="tree-", dir="/tmp"))
        self.bin = self.home / "bin"
        self.work = self.home / "work"
        for folder in (self.bin, self.work):
            folder.mkdir(parents=True)
        (self.home / "run").mkdir(mode=0o700)
        self.env = {
            "HOME": str(self.home),
            "PATH": f"{self.bin}:{os.environ['PATH']}",
            "LANG": "C.UTF-8",
            "HC_SESSION": "t" + uuid.uuid4().hex[:8],
            "XDG_RUNTIME_DIR": str(self.home / "run"),
        }

    def hc(self, *args, ok=True):
        done = subprocess.run(["hc", *args], env=self.env, capture_output=True, text=True, timeout=60)
        if ok and done.returncode:
            raise AssertionError(f"hc {args}: {done.stderr}")
        return done.stdout

    @staticmethod
    def until(check, seconds=15):
        end = time.time() + seconds
        while time.time() < end:
            result = check()
            if result:
                return result
            time.sleep(0.1)
        raise AssertionError("timed out waiting")

    def close(self):
        if (self.home / "run" / "herdr-core").exists():
            for t in json.loads(self.hc("ls", "--json"))["terminals"]:
                self.hc("kill", t["address"], ok=False)
            self.hc("server", "stop", ok=False)
        shutil.rmtree(self.home, ignore_errors=True)
