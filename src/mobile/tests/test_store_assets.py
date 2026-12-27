"""Check policy delivery and platform declarations without an emulator."""

import importlib.util
import json
import plistlib
from pathlib import Path
import unittest
import xml.etree.ElementTree as ET

MOBILE = Path(__file__).resolve().parents[1]
spec = importlib.util.spec_from_file_location("policy_site", MOBILE / "scripts/build_policy_site.py")
policy_site = importlib.util.module_from_spec(spec)
spec.loader.exec_module(policy_site)
ANDROID = "{http://schemas.android.com/apk/res/android}"


class StoreAssetsTest(unittest.TestCase):
    def test_public_pages_match_all_bundled_documents(self):
        policy_site.build(check=True)
        self.assertEqual(len(policy_site.DOCUMENTS), 5)
        for name in policy_site.DOCUMENTS:
            html = (policy_site.DESTINATION / f"{name}.html").read_text(encoding="utf-8")
            self.assertNotIn("<script", html)
            self.assertNotIn("<iframe", html)
            self.assertIn('lang="en"', html)

    def test_policy_page_escapes_document_markup(self):
        html = policy_site.render_document('Title & more\n\n<script>alert("test")</script>')
        self.assertIn("Title &amp; more", html)
        self.assertIn("&lt;script&gt;", html)
        self.assertNotIn("<script>", html)

    def test_support_urls_are_clickable_and_escaped(self):
        html = policy_site.render_document('Support\n\nhttps://example.com/?a=1&b="two"')
        self.assertIn('<a href="https://example.com/?a=1&amp;b=&quot;two&quot;">', html)

    def test_policy_urls_exclude_surrounding_punctuation(self):
        issues = "https://github.com/Dumdart/SimNotes/issues"
        wiki = "https://example.com/Topic_(notes)"
        for text, expected in [
            (f"Contact {issues}. This tracker is public.", f'<a href="{issues}">{issues}</a>.'),
            (f"Read the reference ({wiki}).", f'(<a href="{wiki}">{wiki}</a>).'),
        ]:
            with self.subTest(text=text):
                self.assertIn(expected, policy_site.render_document(f"Support\n\n{text}"))

    def test_android_only_requests_network_permissions_and_backs_up_notebooks(self):
        root = MOBILE / "androidApp/src/main"
        manifest = ET.parse(root / "AndroidManifest.xml").getroot()
        self.assertEqual({p.get(ANDROID + "name") for p in manifest.findall("uses-permission")},
                         {"android.permission.INTERNET", "android.permission.ACCESS_LOCAL_NETWORK"})
        app = manifest.find("application")
        self.assertEqual(app.get(ANDROID + "networkSecurityConfig"), "@xml/network_security_config")
        self.assertEqual(app.get(ANDROID + "fullBackupContent"), "@xml/backup_rules")
        self.assertEqual(app.get(ANDROID + "dataExtractionRules"), "@xml/data_extraction_rules")
        for name, count in [("backup_rules.xml", 1), ("data_extraction_rules.xml", 2)]:
            rules = ET.parse(root / "res/xml" / name).getroot()
            includes = list(rules.iter("include"))
            self.assertEqual(len(includes), count)
            self.assertTrue(all(node.attrib == {"domain": "file", "path": "notebooks.json"}
                                for node in includes))

    def test_ios_manifest_declares_no_tracking_or_collected_data(self):
        with (MOBILE / "iosApp/iosApp/PrivacyInfo.xcprivacy").open("rb") as stream:
            manifest = plistlib.load(stream)
        self.assertFalse(manifest["NSPrivacyTracking"])
        self.assertEqual(manifest["NSPrivacyTrackingDomains"], [])
        self.assertEqual(manifest["NSPrivacyCollectedDataTypes"], [])
        declarations = {item["NSPrivacyAccessedAPIType"]: item["NSPrivacyAccessedAPITypeReasons"]
                        for item in manifest["NSPrivacyAccessedAPITypes"]}
        self.assertEqual(declarations["NSPrivacyAccessedAPICategoryFileTimestamp"], ["C617.1"])
        self.assertEqual(declarations["NSPrivacyAccessedAPICategorySystemBootTime"], ["35F9.1"])
        project = (MOBILE / "iosApp/iosApp.xcodeproj/project.pbxproj").read_text()
        exceptions = project.split("membershipExceptions = (", 1)[1].split(");", 1)[0]
        self.assertNotIn("PrivacyInfo.xcprivacy", exceptions)

    def test_ios_icon_catalog_resolves_its_image(self):
        folder = MOBILE / "iosApp/iosApp/Assets.xcassets/AppIcon.appiconset"
        catalog = json.loads((folder / "Contents.json").read_text())
        icons = [item["filename"] for item in catalog["images"] if "filename" in item]
        self.assertTrue(icons)
        self.assertTrue(all((folder / filename).is_file() for filename in icons))
