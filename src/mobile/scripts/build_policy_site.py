"""Build public policy pages from the same text bundled in the mobile app."""

import argparse
from html import escape
from pathlib import Path
import re

MOBILE = Path(__file__).resolve().parents[1]
RESOURCES = MOBILE / "shared/src/commonMain/composeResources/files"
DESTINATION = MOBILE / "docs/store-site"
DOCUMENTS = {
    "privacy": "privacy_policy.txt",
    "terms": "terms_of_use.txt",
    "support": "support.txt",
    "licenses": "third_party_notices.txt",
    "font-license": "comic_neue_ofl.txt",
}


def render_document(text):
    paragraphs = text.strip().split("\n\n")
    title = paragraphs[0].strip()
    body = f"<h1>{escape(title)}</h1>\n" + "\n".join(
        f"<p>{render_paragraph(paragraph.strip())}</p>" for paragraph in paragraphs[1:]
    )
    links = " · ".join(
        f'<a href="{slug}.html">{label}</a>' for slug, label in (
            ("privacy", "Privacy policy"), ("terms", "Terms of use"),
            ("support", "Support"), ("licenses", "Licenses"),
            ("font-license", "Font license"),
        )
    )
    return f'''<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="color-scheme" content="light dark">
<meta name="referrer" content="no-referrer">
<title>{escape(title)}</title>
<style>
body {{ margin: 0 auto; max-width: 46rem; padding: 2rem 1.25rem; font: 1.05rem/1.65 system-ui, sans-serif; }}
nav {{ margin-bottom: 2rem; }}
h1 {{ line-height: 1.2; }}
p {{ white-space: pre-wrap; overflow-wrap: anywhere; }}
a {{ color: inherit; text-underline-offset: .2em; }}
</style>
</head>
<body>
<nav aria-label="SimNotes information">{links}</nav>
<main>{body}</main>
</body>
</html>
'''


def render_paragraph(text):
    return "".join(
        render_link(part) if index % 2 else escape(part)
        for index, part in enumerate(re.split(r"(https://[^\s]+)", text))
    )


def render_link(text):
    url = text.rstrip(".,;:!?")
    while url.endswith(")") and url.count(")") > url.count("("):
        url = url[:-1].rstrip(".,;:!?")
    safe_url = escape(url)
    return f'<a href="{safe_url}">{safe_url}</a>{escape(text[len(url):])}'


def build(check=False):
    expected = {
        f"{slug}.html": render_document((RESOURCES / filename).read_text(encoding="utf-8"))
        for slug, filename in DOCUMENTS.items()
    }
    expected["index.html"] = expected["support.html"]
    if check:
        stale = [name for name, content in expected.items()
                 if not (DESTINATION / name).exists()
                 or (DESTINATION / name).read_text(encoding="utf-8") != content]
        if stale:
            raise SystemExit("Policy site needs rebuilding: " + ", ".join(stale))
    else:
        DESTINATION.mkdir(parents=True, exist_ok=True)
        for name, content in expected.items():
            (DESTINATION / name).write_text(content, encoding="utf-8", newline="\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="Fail if public pages differ from app text")
    build(parser.parse_args().check)
