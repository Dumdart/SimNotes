"""Refresh live note drafts against a loopback server on an isolated emulator."""

from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
import threading
import time
import unittest

import test_android_composer as composer


class SnapshotHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.server.offline.is_set():
            self.send_error(503)
            self.server.failed.set()
            return
        if self.server.snapshot["revision"] == 2:
            self.server.refreshed.set()
        self.respond()

    def do_POST(self):
        request = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.server.snapshot = dict(self.server.snapshot, revision=3, notebooks=request["notebooks"])
        self.respond()
        self.server.uploaded.set()

    def respond(self):
        body = json.dumps(self.server.snapshot).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


@unittest.skipUnless(os.environ.get("SIMNOTES_TEST_SERIAL"), "Requires an isolated emulator")
class SyncEditorTest(unittest.TestCase):
    adb = composer.ComposerTest.adb
    shell = composer.ComposerTest.shell
    tree = composer.ComposerTest.tree
    find = composer.ComposerTest.find
    tap = composer.ComposerTest.tap

    def setUp(self):
        self.assertEqual(self.shell("getprop", "ro.kernel.qemu"), "1")
        self.server = ThreadingHTTPServer(("127.0.0.1", 0), SnapshotHandler)
        self.server.uploaded = threading.Event()
        self.server.offline = threading.Event()
        self.server.failed = threading.Event()
        self.server.refreshed = threading.Event()
        threading.Thread(target=self.server.serve_forever, daemon=True).start()
        self.addCleanup(self.server.server_close)
        self.addCleanup(self.server.shutdown)
        port = self.server.server_port
        self.adb("reverse", f"tcp:{port}", f"tcp:{port}")
        self.addCleanup(self.adb, "reverse", "--remove", f"tcp:{port}")
        self.addCleanup(self.shell, "am", "force-stop", "android.simnotes")
        self.shell("am", "force-stop", "android.simnotes")
        self.shell("run-as", "android.simnotes", "mkdir", "-p", "files", "shared_prefs")
        note = {"id": "m", "text": "Milk", "isDone": False}
        self.book = {"id": "shop", "name": "Shopping", "notes": [note]}
        self.server.snapshot = {"serverId": "test", "revision": 1, "notebooks": [self.book]}
        connection = {"url": f"http://127.0.0.1:{port}", "baseline": self.server.snapshot,
                      "clientId": "phone", "credentialId": "fixture"}
        library = {"notebooks": [self.book], "connection": connection}
        self.adb("exec-in", "run-as", "android.simnotes", "tee", "files/notebooks.json",
                 contents=json.dumps(library).encode())
        self.adb("exec-in", "run-as", "android.simnotes", "tee", "shared_prefs/server.xml",
                 contents=b'<map><string name="fixture"></string></map>')
        self.shell("am", "start", "-W", "-n", "android.simnotes/.MainActivity")
        self.tap("Shopping")

    def edit_existing_note(self):
        self.tap("Edit note", "content-desc")
        self.find("Save")
        self.shell("input", "keyevent", "KEYCODE_MOVE_END")
        self.shell("input", "text", "shake")
        self.find("Milkshake")

    def refresh(self, books):
        self.server.snapshot = dict(self.server.snapshot, revision=2, notebooks=books)
        self.assertTrue(self.server.refreshed.wait(45), "Expected automatic sync with the editor open")
        for _ in range(25):
            saved = self.adb("exec-out", "run-as", "android.simnotes", "cat", "files/notebooks.json")
            if json.loads(saved)["connection"]["baseline"]["revision"] == 2:
                break
            time.sleep(0.3)
        else:
            self.fail("Remote refresh did not reach the device")

    def refresh_and_save(self, books):
        self.edit_existing_note()
        self.refresh(books)
        self.find("Milkshake")
        self.tap("Save")
        self.assertTrue(self.server.uploaded.wait(10))
        book, = self.server.snapshot["notebooks"]
        note, = book["notes"]
        self.assertEqual(note["text"], "Milkshake")
        return book, note

    def test_completion_keeps_editor_and_save_preserves_done(self):
        done = dict(self.book["notes"][0], isDone=True)
        _, note = self.refresh_and_save([dict(self.book, notes=[done])])
        self.assertTrue(note["isDone"])
        self.assertEqual(note["id"], "m")

    def test_deleted_note_saves_as_new_copy(self):
        book, note = self.refresh_and_save([dict(self.book, notes=[])])
        self.assertEqual(book["id"], "shop")
        self.assertNotEqual(note["id"], "m")

    def test_cancel_keeps_remote_deletion(self):
        self.edit_existing_note()
        self.refresh([dict(self.book, notes=[])])
        self.find("Milkshake")
        self.tap("Cancel")
        self.find("Write a note")
        saved = self.adb("exec-out", "run-as", "android.simnotes", "cat", "files/notebooks.json")
        # Kotlin serialization omits the default empty notes list on disk.
        self.assertEqual(json.loads(saved)["notebooks"][0].get("notes", []), [])
        self.assertFalse(self.server.uploaded.is_set())

    def test_deleted_notebook_saves_draft_in_new_notebook(self):
        book, note = self.refresh_and_save([])
        self.assertEqual(book["name"], "Shopping")
        self.assertNotEqual(book["id"], "shop")
        self.assertNotEqual(note["id"], "m")

    def start_new_note(self):
        self.tap("Write a note")
        self.find("New note")
        self.shell("input", "text", "Apples")
        self.find("Apples")

    def test_sync_failure_keeps_draft_editable_without_settings_shortcut(self):
        self.start_new_note()
        self.server.offline.set()
        self.assertTrue(self.server.failed.wait(45), "Expected automatic sync to fail")
        self.find("Apples")
        labels = [node.get("text") for node in self.tree().iter("node")]
        self.assertNotIn("Server settings", labels)
        self.assertNotIn("Sync failed", labels)
        self.server.offline.clear()
        self.assertFalse(self.server.uploaded.is_set())
        self.tap("Save note")
        self.assertTrue(self.server.uploaded.wait(10))
        book, = self.server.snapshot["notebooks"]
        self.assertEqual(book["id"], "shop")
        self.assertCountEqual([note["text"] for note in book["notes"]], ["Milk", "Apples"])

    def test_home_indicator_retries_and_settings_explain_http(self):
        self.tap("Back", "content-desc")
        self.server.offline.set()
        self.tap("Synced. Sync now", "content-desc")
        self.assertTrue(self.server.failed.wait(10))
        self.server.offline.clear()
        self.tap("Not synced. Retry sync", "content-desc")
        self.find("Synced. Sync now", "content-desc")
        self.tap("Settings", "content-desc")
        self.tap("HTTP security warning", "content-desc")
        self.assertFalse(any(node.get("text", "").startswith("HTTP sends notes")
                             for node in self.tree().iter("node")))
        self.shell("input", "swipe", "350", "900", "350", "300", "300")
        self.find("Not synced")
        self.find("Server not reached")
        self.find("Synced")

    def test_new_note_survives_remote_notebook_deletion(self):
        self.start_new_note()
        self.refresh([])
        self.find("Apples")
        self.assertFalse(self.server.uploaded.is_set())
        self.tap("Save note")
        self.assertTrue(self.server.uploaded.wait(10))
        book, = self.server.snapshot["notebooks"]
        note, = book["notes"]
        self.assertEqual(book["name"], "Shopping")
        self.assertNotEqual(book["id"], "shop")
        self.assertEqual(note["text"], "Apples")
        self.assertFalse(note["isDone"])
        self.find("Write a note")

    def test_new_note_collapsed_draft_can_be_discarded_after_deletion(self):
        self.start_new_note()
        self.tap("Shopping")
        self.find("Write a note")
        self.refresh([])
        self.find("Apples")
        self.tap("Cancel")
        self.find("No notebooks yet")
        self.assertFalse(self.server.uploaded.is_set())
