import subprocess
import unittest


class Herdr(unittest.TestCase):
    def test_it_runs_a_terminal(self):
        subprocess.run(["hc", "run", "--bg", "--name", "hello", "sleep", "60"], check=True)
        self.assertIn("hello", subprocess.check_output(["hc", "ls", "--json"], text=True))
