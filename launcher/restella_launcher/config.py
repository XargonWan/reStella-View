"""Configuration: JSON file, overridable by environment and command line flags."""
from __future__ import annotations

import json
import os
import sys
from dataclasses import asdict, dataclass, field
from pathlib import Path

DEFAULT_BASE_URL = "https://xargonwan.github.io/reStella-View/api/v1"


def _dir(env_var: str, win: str, mac: str, xdg_env: str, xdg_default: str) -> Path:
    if os.environ.get(env_var):
        return Path(os.environ[env_var])
    home = Path.home()
    if sys.platform.startswith("win"):
        return Path(os.environ.get(win, home / "AppData" / "Roaming")) / "reStellaView"
    if sys.platform == "darwin":
        return home / "Library" / mac / "reStellaView"
    return Path(os.environ.get(xdg_env, home / xdg_default)) / "restella-view"


def config_dir() -> Path:
    return _dir("RESTELLA_CONFIG_DIR", "APPDATA", "Application Support", "XDG_CONFIG_HOME", ".config")


def cache_dir() -> Path:
    return _dir("RESTELLA_CACHE_DIR", "LOCALAPPDATA", "Caches", "XDG_CACHE_HOME", ".cache")


@dataclass
class Config:
    base_url: str = DEFAULT_BASE_URL          # https URL or a local directory (offline mirror)
    rom_dirs: list[str] = field(default_factory=list)
    system_dir: str = ""                      # frontend system/BIOS directory containing BS-X.bin
    schedule_variant: str = "auto"            # auto | world | jp (auto: Japan if the language or the BS-X BIOS is Japanese)
    climate: str = "auto"                     # town seasons (World): auto (OS timezone) | northern | southern | tropical
    bios_patches: bool = True                 # in-memory BIOS text fixes (bios_patch.py); the BIOS file is never changed
    bios_translation: str = "auto"            # English BIOS (fan translation) for a Japanese BIOS: auto (World) | on | off
    language: str = ""                        # overrides the environment language for the variant choice (e.g. "ja")
    core_path: str = ""                       # Libretro core, e.g. snes9x_libretro.so
    frontend_command: list[str] = field(default_factory=lambda: ["retroarch"])
    frontend_args: list[str] = field(default_factory=list)   # extra args, e.g. ["--fullscreen"]

    @classmethod
    def load(cls) -> "Config":
        p = config_dir() / "config.json"
        data = json.loads(p.read_text()) if p.exists() else {}
        cfg = cls(**{k: v for k, v in data.items() if k in cls.__dataclass_fields__})
        cfg.base_url = os.environ.get("RESTELLA_BASE_URL", cfg.base_url)
        if os.environ.get("RESTELLA_ROM_DIRS"):
            cfg.rom_dirs = os.environ["RESTELLA_ROM_DIRS"].split(os.pathsep)
        cfg.system_dir = os.environ.get("RESTELLA_SYSTEM_DIR", cfg.system_dir)
        cfg.core_path = os.environ.get("RESTELLA_CORE", cfg.core_path)
        cfg.schedule_variant = os.environ.get("RESTELLA_VARIANT", cfg.schedule_variant)
        cfg.climate = os.environ.get("RESTELLA_CLIMATE", cfg.climate)
        if cfg.climate not in ("northern", "southern", "tropical"):
            cfg.climate = "auto"
        if os.environ.get("RESTELLA_FRONTEND"):
            import shlex
            cfg.frontend_command = shlex.split(os.environ["RESTELLA_FRONTEND"])
        return cfg

    def save(self) -> Path:
        p = config_dir() / "config.json"
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(json.dumps(asdict(self), indent=2) + "\n")
        return p
