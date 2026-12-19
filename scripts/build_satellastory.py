"""Build the upstream historical wiki with local preservation additions."""
import sys
from pathlib import Path
import shutil
import yaml
from mkdocs.commands.build import build
from mkdocs.config import load_config

def main():
    source, output = map(lambda x: Path(x).resolve(), sys.argv[1:])
    root = Path(__file__).resolve().parents[1]
    shutil.copyfile(root / "website" / "wiki-preservation.md", source / "docs/community/preservation-updates.md")
    config_path = source / "mkdocs.yml"
    # Preserve upstream Python-specific Markdown extension tags by editing only known lines.
    raw = config_path.read_text()
    raw = raw.replace("repo_url: https://github.com/anomalyco/satellaview-history", "repo_url: https://github.com/XargonWan/SatellaStory")
    raw = raw.replace("link: https://github.com/anomalyco/satellaview-history", "link: https://github.com/XargonWan/SatellaStory")
    raw = raw.replace("    - Restoration Projects: community/restoration-projects.md", "    - Restoration Projects: community/restoration-projects.md\n    - Preservation Updates: community/preservation-updates.md")
    raw = raw.replace("  - Home: index.md", "  - reStella View: https://xargonwan.github.io/reStella-View/\n  - Home: index.md")
    config_path.write_text(raw)
    build(load_config(config_file=str(config_path), site_dir=str(output)))


if __name__ == '__main__':
    main()
