"""The real Herdr app on a virtual display: read what's on screen, click on it."""
import csv
import io
import os
import subprocess
import time

from PIL import Image, ImageOps

from sandbox import TreeTest

until = TreeTest.until
SIDEBAR = 278  # pixels from the left that are read


class Desktop:
    def __init__(self, box):
        self.box = box
        read, write = os.pipe()
        self.display = subprocess.Popen(["Xvfb", "-displayfd", str(write), "-screen", "0", "1280x800x24", "-nolisten", "tcp"],
                                        pass_fds=[write], stderr=subprocess.DEVNULL)
        box.env.update(DISPLAY=f":{os.read(read, 10).decode().strip()}", HERDR_APP_NO_UPDATE="1", DO_NOT_TRACK="1", LP_NUM_THREADS="2")
        self.wm = subprocess.Popen(["openbox"], env=box.env, stderr=subprocess.DEVNULL)
        config = box.home / ".config/herdr-app"
        config.mkdir(parents=True)
        (config / "shared.json").write_text('{"frame.welcomed": "test"}')
        self.log = open(box.home / "app.log", "w")
        self.start()

    def start(self):
        self.app = subprocess.Popen(["dbus-run-session", "herdr-app"], env=self.box.env, cwd=self.box.work,
                                    stdout=self.log, stderr=self.log)
        try:
            until(lambda: self.herdr("status", ok=False), 30)
        except AssertionError:
            raise AssertionError("the app didn't start:\n" + (self.box.home / "app.log").read_text()[-3000:])

    def stop(self):
        self.app.terminate()
        self.app.wait(10)

    def close(self):
        self.stop()
        for process in (self.wm, self.display):
            process.terminate()
            process.wait(10)

    def herdr(self, *args, ok=True):
        done = subprocess.run(["herdr-app", *args], env=self.box.env, capture_output=True, text=True, timeout=20)
        if done.returncode and ok:
            raise AssertionError(f"herdr-app {args}: {done.stdout}{done.stderr}")
        return "" if done.returncode else done.stdout

    def words(self):
        """The words in the sidebar as (top, left, text), one list per line of text, from top to bottom."""
        shot = self.box.home / "shot.png"
        self.herdr("shot", str(shot))
        whole = Image.open(shot).convert("L")
        image = ImageOps.autocontrast(whole.crop((0, 0, SIDEBAR, whole.height)))
        empty = image.getpixel((2, image.height - 2))
        ink = [any(abs(p - empty) > 60 for p in image.crop((0, y, SIDEBAR, y + 1)).tobytes()) for y in range(image.height)]
        lines, top = [], None
        for y, inked in enumerate([*ink, False]):
            if inked and top is None:
                top = y
            elif not inked and top is not None:
                if y - top > 5:
                    lines.append(self.read_line(image.crop((0, top - 4, SIDEBAR, y + 4)), top))
                top = None
        return lines

    @staticmethod
    def read_line(line, top):
        png = io.BytesIO()
        line.resize((line.width * 3, line.height * 3), Image.Resampling.LANCZOS).save(png, "PNG")
        out = subprocess.run(["tesseract", "-", "-", "--psm", "7", "tsv"], input=png.getvalue(), capture_output=True,
                             env=dict(os.environ, OMP_THREAD_LIMIT="1")).stdout.decode()
        rows = csv.DictReader(io.StringIO(out), delimiter="\t", quoting=csv.QUOTE_NONE)
        return [(top, int(r["left"]) // 3, r["text"]) for r in rows if (r["text"] or "").strip()]

    def text(self):
        return "\n".join(" ".join(text for _, _, text in line) for line in self.words())

    def shows(self, *lines, seconds=20):
        """Waits until these lines are in the sidebar, in this order."""
        last = ""

        def check():
            nonlocal last
            last = self.text()
            rest = last
            for line in lines:
                if line not in rest:
                    return False
                rest = rest[rest.index(line) + len(line):]
            return True

        try:
            until(check, seconds)
        except AssertionError:
            raise AssertionError(f"never showed {lines}; the sidebar says:\n{last}\nstatus: {self.herdr('status', ok=False)}")

    def click(self, word):
        top, left = next((top, left) for line in self.words() for top, left, text in line if text == word)
        window = subprocess.check_output(["xdotool", "search", "--onlyvisible", "--class", "herdr-app"], env=self.box.env, text=True).split()[-1]
        subprocess.run(["xdotool", "mousemove", "--window", window, str(left + 5), str(top + 5), "click", "1"], env=self.box.env, check=True)
