"""UI regression checks for an isolated emulator with the debug APK installed.

Run with SIMNOTES_TEST_SERIAL=emulator-5570 and adb on PATH.
The tests replace this emulator's SimNotes data with a fixture.
"""

import json
import os
import re
import subprocess
import time
import unittest
import xml.etree.ElementTree as ET


@unittest.skipUnless(os.environ.get("SIMNOTES_TEST_SERIAL"), "Set SIMNOTES_TEST_SERIAL to an isolated emulator")
class ComposerTest(unittest.TestCase):
    def adb(self, *args, contents=None):
        return subprocess.check_output(
            ["adb", "-s", os.environ["SIMNOTES_TEST_SERIAL"], *args],
            input=contents,
            timeout=120,
        )

    def shell(self, *args):
        return self.adb("shell", *args).decode().strip()

    def setUp(self):
        self.assertEqual(self.shell("getprop", "ro.kernel.qemu"), "1", "Use an isolated emulator")
        self.shell("am", "force-stop", "android.simnotes")
        self.shell("run-as", "android.simnotes", "mkdir", "-p", "files")
        fixture = [{"id": "notebook", "name": "Quick notes", "notes": [
            {"id": "note", "text": "Window light is best", "isDone": False},
        ]}]
        self.adb(
            "exec-in", "run-as", "android.simnotes", "tee", "files/notebooks.json",
            contents=json.dumps(fixture).encode(),
        )
        self.shell("am", "start", "-W", "-n", "android.simnotes/.MainActivity")
        self.tap("Quick notes")

    def tree(self):
        for _ in range(4):
            result = self.shell("uiautomator", "dump", "/sdcard/simnotes-test.xml")
            if "dumped to" in result:
                return ET.fromstring(self.adb("exec-out", "cat", "/sdcard/simnotes-test.xml"))
            time.sleep(0.5)
        self.fail("Unable to capture UI")

    def find(self, value, attribute="text"):
        root = self.tree()
        nodes = [node for node in root.iter("node") if node.get(attribute) == value]
        visible = [(node.get("text"), node.get("content-desc")) for node in root.iter("node")
                   if node.get("text") or node.get("content-desc")]
        self.assertEqual(len(nodes), 1, f"Expected one {attribute}={value!r}, found {visible}")
        return nodes[0]

    def tap(self, value, attribute="text"):
        bounds = self.find(value, attribute).get("bounds")
        left, top, right, bottom = map(int, re.findall(r"\d+", bounds))
        self.shell("input", "tap", str((left + right) // 2), str((top + bottom) // 2))
        time.sleep(0.5)

    def open_composer(self):
        self.tap("Write a note")
        self.find("New note")

    def assert_collapsed(self):
        self.find("Write a note")
        self.assertFalse(any(node.get("text") == "Save note" for node in self.tree().iter("node")))

    def test_tapping_heading_dismisses_and_reopening_retains_draft(self):
        self.open_composer()
        self.shell("input", "text", "Unfinished")
        self.find("Unfinished")
        self.tap("Quick notes")
        self.assert_collapsed()
        self.open_composer()
        self.find("Unfinished")
        self.tap("Save note")
        self.assert_collapsed()
        self.find("Unfinished")

    def test_tapping_blank_space_and_cancel_both_dismiss(self):
        self.open_composer()
        # The space below the composer belongs to the notebook surface.
        size = self.shell("wm", "size")
        width, height = map(int, re.findall(r"(\d+)x(\d+)", size)[-1])
        self.shell("input", "tap", str(width // 2), str(height // 2))
        self.assert_collapsed()
        self.open_composer()
        self.tap("Cancel")
        self.assert_collapsed()

    def test_tapping_edit_dismisses_composer_and_opens_editor_in_one_tap(self):
        self.open_composer()
        self.tap("Edit note", "content-desc")
        self.find("Save")
        self.find("Delete")

    def test_tapping_input_keeps_composer_open(self):
        self.open_composer()
        self.tap("New note")
        self.shell("input", "text", "Another")
        self.find("Save note")
        self.tap("Save note")
        self.assert_collapsed()
        self.find("Another")


if __name__ == "__main__":
    unittest.main()
