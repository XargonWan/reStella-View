"""Build the local SatellaStory archive with reStella navigation and styling."""
import sys
from pathlib import Path
import shutil
from mkdocs.commands.build import build
from mkdocs.config import load_config

def main():
    source, output = map(lambda x: Path(x).resolve(), sys.argv[1:])
    root = Path(__file__).resolve().parents[1]
    shutil.copyfile(root / "website/wiki-preservation.md", source / "docs/community/preservation-updates.md")
    shutil.copyfile(root / "website/wiki-theme.css", source / "docs/restella-theme.css")
    overrides = source / "overrides"
    overrides.mkdir(exist_ok=True)
    shutil.copyfile(root / "website/wiki-main.html", overrides / "main.html")
    config_path = source / "mkdocs.yml"
    raw = config_path.read_text()
    raw = raw.replace("https://github.com/anomalyco/satellaview-history", "https://github.com/XargonWan/reStella-View")
    raw = raw.replace("  name: material", "  name: material\n  custom_dir: overrides")
    raw = raw.replace("    - scheme: default", "    - scheme: slate", 1)
    raw = raw.replace("    - scheme: slate\n      toggle:\n        icon: material/toggle-switch\n", "    - scheme: default\n      toggle:\n        icon: material/toggle-switch\n")
    raw = raw.replace("      enable_git_follow: false", "      enable_git_follow: false\n      enable_parallel_processing: false")
    raw = raw.replace("    - Restoration Projects: community/restoration-projects.md", "    - Restoration Projects: community/restoration-projects.md\n    - Preservation Updates: community/preservation-updates.md")
    raw = "site_url: https://xargonwan.github.io/reStella-View/satellastory/\nextra_css:\n  - restella-theme.css\n" + raw
    config_path.write_text(raw)
    build(load_config(config_file=str(config_path), site_dir=str(output)))
    integrate_pages(output, root)


def integrate_pages(output, root):
    from bs4 import BeautifulSoup
    import os
    shell = BeautifulSoup((root / "website/index.html").read_text(), "html.parser")
    for page in output.rglob("*.html"):
        doc = BeautifulSoup(page.read_text(), "html.parser")
        article = doc.select_one("article.md-content__inner")
        if article is None:
            continue
        base = os.path.relpath(output.parent, page.parent).replace(os.sep, "/") + "/"
        wiki = os.path.relpath(output, page.parent).replace(os.sep, "/") + "/"
        header = BeautifulSoup(str(shell.header), "html.parser").header
        header.select_one(".brand")["href"] = base
        header.select_one(".logo")["src"] = base + "logo.png"
        links = header.select(".main-nav a")
        links[0]["href"] = base + "#program"
        links[0].attrs.pop("aria-current", None)
        links[1]["href"] = wiki
        links[1]["aria-current"] = "page"
        right = header.select_one(".header-right")
        if right:
            right.decompose()
        sidebar = doc.select_one(".md-sidebar--primary .md-sidebar__inner")
        nav = BeautifulSoup(str(sidebar), "html.parser") if sidebar else BeautifulSoup("", "html.parser")
        for el in nav.select("input, label, svg"):
            el.decompose()
        for el in nav.select("a"):
            if not el.get_text(strip=True):
                el.decompose()
        title = doc.title.get_text() if doc.title else "SatellaStory"
        # Keep the generated article and relative links, but replace the separate MkDocs shell.
        page.write_text(f"""<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>{title}</title><link rel="stylesheet" href="{base}style.css"><link rel="stylesheet" href="{base}wiki-native.css"><link rel="icon" href="{base}favicon.png"></head><body>{header}<main class="wiki-layout"><aside class="panel wiki-sidebar"><a href="{wiki}"><strong>SatellaStory</strong></a>{nav}</aside><article class="panel wiki-article">{article}</article></main><footer><a href="{base}">reStella View</a><a href="{wiki}">SatellaStory</a></footer></body></html>""", encoding="utf-8")

if __name__ == "__main__":
    main()
