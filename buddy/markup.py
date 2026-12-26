"""The small part of Obsidian Markdown that inbox tasks use."""
from __future__ import annotations

import re
from html import escape
from pathlib import Path

from .vault import note_url

TOKEN = re.compile(
    r"`(?P<code>[^`]+)`"
    r"|\[\[(?P<wiki>[^\]|]+)(?:\|(?P<alias>[^\]]+))?\]\]"
    r"|\[(?P<label>[^\]]+)\]\((?P<href>[^)\s]+)\)"
    r"|\*\*(?P<bold>.+?)\*\*"
    r"|(?P<url>https?://[^\s<>)\]]+)"
    r"|(?:(?<=\s)|^)#(?P<tag>[A-Za-z][\w/-]*)"
)
SAFE_LINK = re.compile(r"(?:https?|obsidian)://", re.I)


def render(text: str, vault: Path) -> dict:
    """Plain text, HTML, links and tags for one task."""
    plain, html, links, tags = [], [], [], []

    def link(label: str, url: str) -> None:
        plain.append(label)
        if not SAFE_LINK.match(url):
            html.append(escape(label))
            return
        html.append(f'<a href="{escape(url)}">{escape(label)}</a>')
        links.append({"label": label, "url": url})

    end = 0
    for match in TOKEN.finditer(text):
        plain.append(text[end:match.start()])
        html.append(escape(text[end:match.start()]))
        end = match.end()
        if match["code"]:
            plain.append(match["code"])
            html.append(f"<code>{escape(match['code'])}</code>")
        elif match["wiki"]:
            target = match["wiki"]
            link(match["alias"] or target.split("/")[-1], note_url(vault, target))
        elif match["label"]:
            link(match["label"], match["href"])
        elif match["bold"]:
            plain.append(match["bold"])
            html.append(f"<b>{escape(match['bold'])}</b>")
        elif match["url"]:
            link(match["url"], match["url"])
        else:
            tags.append(match["tag"])
    plain.append(text[end:])
    html.append(escape(text[end:]))
    return {
        "plain": " ".join("".join(plain).split()),
        "html": " ".join("".join(html).split()),
        "links": links,
        "tags": tags,
    }
