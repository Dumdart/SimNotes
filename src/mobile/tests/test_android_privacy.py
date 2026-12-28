"""Privacy and deletion flows on the explicitly selected isolated emulator."""

import json
import os
import unittest

import test_android_composer as composer


@unittest.skipUnless(os.environ.get("SIMNOTES_TEST_SERIAL"), "Set SIMNOTES_TEST_SERIAL to an isolated emulator")
class PrivacyTest(unittest.TestCase):
    adb = composer.ComposerTest.adb
    shell = composer.ComposerTest.shell
    tree = composer.ComposerTest.tree
    find = composer.ComposerTest.find
    tap = composer.ComposerTest.tap

    def setUp(self):
        self.assertEqual(self.shell("getprop", "ro.kernel.qemu"), "1", "Use an isolated emulator")
        self.shell("am", "force-stop", "android.simnotes")
        self.shell("run-as", "android.simnotes", "mkdir", "-p", "files")
        fixture = [{"id": "notebook", "name": "Quick notes", "notes": [
            {"id": "done", "text": "Private done note", "isDone": True},
            {"id": "active", "text": "Private active note", "isDone": False},
        ]}]
        self.saved = json.dumps(fixture).encode()
        self.adb("exec-in", "run-as", "android.simnotes", "tee", "files/notebooks.json", contents=self.saved)
        self.shell("am", "start", "-W", "-n", "android.simnotes/.MainActivity")

    def saved_data(self):
        return self.adb("exec-out", "run-as", "android.simnotes", "cat", "files/notebooks.json")

    def open_about(self):
        self.tap("About & privacy", "content-desc")
        self.find("About SimNotes")

    def test_notebook_cover_previews_only_active_notes_and_opens_notebook(self):
        self.find("Private active note")
        nodes = list(self.tree().iter("node"))
        self.assertFalse(any(node.get("text") == "Private done note" for node in nodes))
        self.assertFalse(any("sync" in node.get("content-desc", "").lower() for node in nodes))
        self.tap("Quick notes")
        self.find("Write a note")

    def test_sync_is_opt_in_and_invalid_settings_keep_local_notes(self):
        self.tap("Settings", "content-desc")
        self.find("Server settings")
        self.tap("Enable sync")
        self.tap("Connect")
        self.find("Enter a valid server URL.")
        self.shell("input", "keyevent", "4")
        self.find("Quick notes")
        self.assertEqual(self.saved_data(), self.saved)

    def reveal(self, text):
        for _ in range(5):
            if any(node.get("text") == text for node in self.tree().iter("node")):
                return
            self.shell("input", "swipe", "500", "1700", "500", "650", "300")
        self.fail(f"Unable to scroll to {text}")

    def test_all_documents_open_and_back_returns_to_notes(self):
        self.open_about()
        for button, heading in [
            ("Privacy policy", "SimNotes Privacy Policy"),
            ("Terms of use", "SimNotes Terms of Use"),
            ("Support", "SimNotes Support"),
            ("Open-source licenses", "Open-source licenses"),
            ("Comic Neue font license", "Copyright 2014 The Comic Neue Project Authors (https://github.com/crozynski/comicneue)"),
        ]:
            self.tap(button)
            self.find(heading)
            self.shell("input", "keyevent", "4")
            self.find("About SimNotes")
        self.shell("input", "keyevent", "4")
        self.find("Quick notes")
        self.assertEqual(self.saved_data(), self.saved)

    def test_cancel_keeps_notes_and_confirm_deletes_them_after_restart(self):
        self.open_about()
        self.reveal("Delete all notes")
        self.tap("Delete all notes")
        self.tap("Cancel")
        self.assertEqual(self.saved_data(), self.saved)
        self.tap("Delete all notes")
        self.tap("Delete everything")
        self.find("All notes on this device were deleted.")
        self.assertEqual(json.loads(self.saved_data()), [])
        self.shell("am", "force-stop", "android.simnotes")
        self.shell("am", "start", "-W", "-n", "android.simnotes/.MainActivity")
        self.find("No notebooks yet")

    def test_privacy_remains_accessible_when_saved_data_is_corrupt(self):
        self.shell("am", "force-stop", "android.simnotes")
        self.adb("exec-in", "run-as", "android.simnotes", "tee", "files/notebooks.json", contents=b"{")
        self.shell("am", "start", "-W", "-n", "android.simnotes/.MainActivity")
        self.find("Unable to open your notebooks.")
        self.open_about()
        self.tap("Privacy policy")
        self.find("SimNotes Privacy Policy")
        self.assertEqual(self.saved_data(), b"{")
