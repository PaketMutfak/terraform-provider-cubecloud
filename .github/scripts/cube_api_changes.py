"""Open an issue for each change to Cube's Platform API.

Run by .github/workflows/cube-api-changes.yml. Standard library and the gh CLI only.

Two sources:
  - The API changelog RSS feed: one issue per new entry, found by its guid.
  - The published OpenAPI spec: one issue when it differs from api/cube-platform-api.yaml,
    found by the published spec's sha256. Refresh the snapshot with `make spec` once the
    provider follows the change, and close the issue.

The issues themselves are the state: an entry or a spec hash that already has an issue,
open or closed, is skipped.
"""

from __future__ import annotations

import difflib
import email.utils
import hashlib
import html
import json
import os
import re
import subprocess
import sys
import urllib.request
import xml.etree.ElementTree as ET
from datetime import date
from pathlib import Path

RSS_URL = "https://docs.cube.dev/api-reference/changelog/rss.xml"
SPEC_URL = "https://docs.cube.dev/api-reference/api.yaml"
SNAPSHOT = Path("api/cube-platform-api.yaml")
LABEL = "cube-api"
CONTENT_NS = "{http://purl.org/rss/1.0/modules/content/}encoded"
# GitHub rejects an issue body over 65536 characters.
MAX_BODY = 60000


def fetch(url: str) -> bytes:
    req = urllib.request.Request(url, headers={"User-Agent": "terraform-provider-cubecloud-ci"})
    with urllib.request.urlopen(req, timeout=60) as resp:
        return resp.read()


def gh(*args: str) -> str:
    return subprocess.run(["gh", *args], check=True, capture_output=True, text=True).stdout


def existing_issue_bodies() -> list[str]:
    out = gh("issue", "list", "--label", LABEL, "--state", "all", "--limit", "1000", "--json", "body")
    return [issue["body"] for issue in json.loads(out)]


def open_issue(title: str, body: str) -> None:
    if len(body) > MAX_BODY:
        body = body[:MAX_BODY] + "\n\n(truncated)"
    url = gh("issue", "create", "--title", title, "--label", LABEL, "--body", body).strip()
    print(f"opened {url}: {title}")


def entry_date(item: ET.Element) -> date:
    """The entry's own date: its title (YYYY-MM-DD) when it is one, else pubDate."""
    title = (item.findtext("title") or "").strip()
    if re.fullmatch(r"\d{4}-\d{2}-\d{2}", title):
        return date.fromisoformat(title)
    return email.utils.parsedate_to_datetime(item.findtext("pubDate") or "").date()


def html_to_text(fragment: str) -> str:
    """Rough HTML to Markdown, enough to read an entry inside an issue."""
    text = re.sub(r"<h\d>(.*?)</h\d>", r"\n### \1\n", fragment)
    text = re.sub(r"<li>", "- ", text)
    text = re.sub(r'<a href="([^"]+)">(.*?)</a>', r"[\2](\1)", text)
    text = re.sub(r"</?code>", "`", text)
    text = re.sub(r"<[^>]+>", "", text)
    return html.unescape(re.sub(r"\n{3,}", "\n\n", text)).strip()


def check_changelog(seen: str, since: date) -> None:
    channel = ET.fromstring(fetch(RSS_URL)).find("channel")
    if channel is None:
        sys.exit("changelog feed has no channel")
    for item in reversed(channel.findall("item")):
        guid = (item.findtext("guid") or "").strip()
        if not guid or f"guid: `{guid}`" in seen:
            continue
        when = entry_date(item)
        if when < since:
            continue
        categories = [c.text for c in item.findall("category") if c.text]
        title = f"Cube API changelog {item.findtext('title')}: {', '.join(categories) or 'update'}"
        body = "\n\n".join([
            f"Cube published an API changelog entry dated {when.isoformat()}: {item.findtext('link')}",
            "Check whether the provider needs a change, for example a renamed field or a removed endpoint.",
            html_to_text(item.findtext(CONTENT_NS) or ""),
            f"guid: `{guid}`",
        ])
        open_issue(title, body)


def operations(spec: str) -> set[str]:
    """METHOD /path for every operation, read from the spec's two-space path layout."""
    ops, current, in_paths = set(), None, False
    for line in spec.splitlines():
        if line == "paths:":
            in_paths = True
            continue
        if in_paths and line and not line.startswith(" "):
            break
        if m := re.fullmatch(r"  (/\S+):", line):
            current = m.group(1)
        elif current and (m := re.fullmatch(r"    (get|put|post|patch|delete):", line)):
            ops.add(f"{m.group(1).upper()} {current}")
    return ops


def check_spec(seen: str) -> None:
    published = fetch(SPEC_URL).decode()
    snapshot = SNAPSHOT.read_text()
    if published == snapshot:
        print("spec matches the snapshot")
        return
    digest = hashlib.sha256(published.encode()).hexdigest()
    if f"sha256: `{digest}`" in seen:
        print(f"spec change {digest[:12]} already has an issue")
        return

    old, new = operations(snapshot), operations(published)
    added, removed = sorted(new - old), sorted(old - new)
    diff = "".join(difflib.unified_diff(
        snapshot.splitlines(keepends=True), published.splitlines(keepends=True),
        fromfile=str(SNAPSHOT), tofile=SPEC_URL, n=2,
    ))
    lines = [
        f"The published Platform API spec ({SPEC_URL}) differs from `{SNAPSHOT}`.",
        "Check whether the provider needs a change, then refresh the snapshot with "
        "`mise exec -- make spec` in a PR that closes this issue.",
        f"Operations added: {len(added)}, removed: {len(removed)}.",
    ]
    lines += [f"- added `{op}`" for op in added] + [f"- removed `{op}`" for op in removed]
    lines += [f"<details><summary>Diff</summary>\n\n```diff\n{diff[:40000]}\n```\n</details>"]
    lines += [f"sha256: `{digest}`"]
    open_issue(f"Cube Platform API spec changed ({digest[:12]})", "\n\n".join(lines))


def main() -> None:
    gh("label", "create", LABEL, "--force", "--color", "7057ff",
       "--description", "A change to Cube's Platform API to follow")
    seen = "\n".join(existing_issue_bodies())
    check_changelog(seen, date.fromisoformat(os.environ["CHANGELOG_SINCE"]))
    check_spec(seen)


if __name__ == "__main__":
    main()
