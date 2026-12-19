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

if __name__ == "__main__":
    main()
