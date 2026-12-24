"""Graphical launcher (Tk, standard library only).

All logic lives in the same functions the headless CLI uses (cli._rows / cli._prepare /
cli._command), so GUI and headless modes cannot disagree.
"""
from __future__ import annotations

import base64
import queue
import subprocess
import threading
import tkinter as tk
from datetime import datetime, timezone
from importlib import resources
from tkinter import filedialog, messagebox, ttk
from types import SimpleNamespace

from . import cli
from .config import Config
from .data import DataUnavailable, Station, parse_utc
from .resolve import READY

BG, PANEL, FG, MUTED, GOLD, LINE = "#0b1030", "#151b4a", "#f5f6ff", "#aeb8db", "#ffdf53", "#334071"
STATUS_COLOR = {"ready": "#6be59a", "missing_rom": "#ff8a8a", "missing_bios": "#ffb86b",
                "download_required": "#8ab4ff", "unsupported_content": MUTED}


def available() -> tuple[bool, str]:
    try:
        root = tk.Tk(); root.destroy()
        return True, ""
    except tk.TclError as exc:
        return False, str(exc)


def _fmt_countdown(seconds: int) -> str:
    s = max(0, int(seconds))
    return f"{s // 3600:02d}:{s % 3600 // 60:02d}:{s % 60:02d}"


def _args(cfg: Config, **kw) -> SimpleNamespace:
    base = dict(json=False, offline=False, no_scan=False, now=None, system_dir=None, core=None, entry="now", dry_run=False)
    base.update(kw)
    return SimpleNamespace(**base)


def requirement_text(row: dict) -> str:
    r = row["requirements"]
    lines = [row["title"], f"Status: {cli.LABEL.get(r['status'], r['status'])}"]
    if row.get("english"):
        lines.append(row["english"])
    for m in r["missing"]:
        if m["kind"] == "rom":
            lines += ["", "Required ROM (supply your own copy; any file name, ZIP is fine):",
                      f"  Title:    {m['title']}", f"  Region:   {m['region']}    Revision: {m['revision']}",
                      f"  SHA-256:  {m['sha256']}", f"  SHA-1:    {m['sha1']}", f"  CRC32:    {m['crc32']}"]
        elif m["kind"] == "bios":
            lines += ["", f"Missing BIOS: {m['name']} ({m.get('region')}) - place it in the system directory (Settings)."]
    if r["status"] == READY:
        lines += ["", "All required files were found locally."]
    return "\n".join(lines)


class App:
    def __init__(self, root: tk.Tk, cfg: Config, now_override: str | None = None):
        self.root, self.cfg = root, cfg
        self.now_override = now_override
        self.rows: list[dict] = []
        self.station: Station | None = None
        self.snap_error = ""
        self.q: queue.Queue = queue.Queue()
        self.busy = False
        self.running = False
        self.launched: set[str] = set()
        self.auto = tk.BooleanVar(value=False)
        self._build()
        self.refresh(network=True)
        self.root.after(200, self._poll)
        self.root.after(1000, self._tick)

    # ----- UI -----
    def _build(self) -> None:
        r = self.root
        r.title("reStella View Launcher"); r.configure(bg=BG); r.geometry("980x820"); r.minsize(760, 700)
        import tkinter.font as tkfont
        fams = set(tkfont.families(r))
        fam = next((f for f in ("Segoe UI", "SF Pro Text", "Helvetica Neue", "Noto Sans", "DejaVu Sans", "Liberation Sans", "Arial") if f in fams), None)
        if fam:
            for n in ("TkDefaultFont", "TkTextFont", "TkMenuFont", "TkHeadingFont"):
                tkfont.nametofont(n).configure(family=fam, size=10)
        st = ttk.Style(r); st.theme_use("clam")
        st.configure(".", background=BG, foreground=FG, fieldbackground=PANEL)
        st.configure("Panel.TFrame", background=PANEL)
        st.configure("TLabel", background=BG, foreground=FG)
        st.configure("Panel.TLabel", background=PANEL, foreground=FG)
        st.configure("Big.TLabel", background=PANEL, foreground=FG, font=("TkDefaultFont", 18, "bold"))
        st.configure("Gold.TLabel", background=PANEL, foreground=GOLD, font=("TkFixedFont", 14, "bold"))
        st.configure("Muted.TLabel", background=PANEL, foreground=MUTED)
        st.configure("TButton", background="#222d5d", foreground=FG, bordercolor="#48578a", padding=6)
        st.map("TButton", background=[("active", "#2e3b78"), ("disabled", "#1a2150")], foreground=[("disabled", "#68729c")])
        st.configure("Accent.TButton", background=GOLD, foreground="#152049", font=("TkDefaultFont", 10, "bold"))
        st.map("Accent.TButton", background=[("active", "#ffe98a"), ("disabled", "#5a5530")], foreground=[("disabled", "#8a8666")])
        st.configure("TCheckbutton", background=BG, foreground=FG)
        st.configure("Treeview", background=PANEL, fieldbackground=PANEL, foreground=FG, rowheight=26, bordercolor=LINE)
        st.configure("Treeview.Heading", background="#222d5d", foreground=FG)
        st.map("Treeview", background=[("selected", "#31449a")])

        top = tk.Frame(r, bg=BG); top.pack(fill="x", padx=14, pady=(10, 4))
        try:
            data = resources.files("restella_launcher").joinpath("assets/logo.png").read_bytes()
            self.logo = tk.PhotoImage(data=base64.b64encode(data))
            tk.Label(top, image=self.logo, bg=BG).pack(side="left")
        except Exception:  # noqa: BLE001  logo is cosmetic
            tk.Label(top, text="reStella View", bg=BG, fg=GOLD, font=("TkDefaultFont", 22, "bold")).pack(side="left")
        right = tk.Frame(top, bg=BG); right.pack(side="right", anchor="n")
        self.conn = ttk.Label(right, text="connecting...", foreground=MUTED); self.conn.pack(anchor="e")
        self.clock = ttk.Label(right, text="", foreground=MUTED); self.clock.pack(anchor="e")

        now = ttk.Frame(r, style="Panel.TFrame", padding=14); now.pack(fill="x", padx=14, pady=6)
        ttk.Label(now, text="ON AIR", style="Gold.TLabel").grid(row=0, column=0, sticky="w")
        self.now_title = ttk.Label(now, text="-", style="Big.TLabel", wraplength=640); self.now_title.grid(row=1, column=0, sticky="w")
        self.now_sub = ttk.Label(now, text="", style="Muted.TLabel"); self.now_sub.grid(row=2, column=0, sticky="w")
        self.next_lbl = ttk.Label(now, text="", style="Panel.TLabel"); self.next_lbl.grid(row=3, column=0, sticky="w", pady=(8, 0))
        btns = ttk.Frame(now, style="Panel.TFrame"); btns.grid(row=0, column=1, rowspan=4, sticky="e", padx=(20, 0))
        now.columnconfigure(0, weight=1)
        self.btn_launch = ttk.Button(btns, text="Tune in now", style="Accent.TButton", command=lambda: self.launch("now")); self.btn_launch.pack(fill="x", pady=2)
        self.btn_sel = ttk.Button(btns, text="Start selected", command=self.launch_selected); self.btn_sel.pack(fill="x", pady=2)
        self.btn_town = ttk.Button(btns, text="Enter BS-X town", command=self.enter_town); self.btn_town.pack(fill="x", pady=2)

        mid = ttk.Frame(r); mid.pack(fill="both", expand=True, padx=14, pady=4)
        cols = ("time", "slot", "show", "status")
        self.tree = ttk.Treeview(mid, columns=cols, show="headings", selectmode="browse", height=8)
        for c, t, w in (("time", "Time (local)", 130), ("slot", "Building", 120), ("show", "Program", 450), ("status", "Status", 130)):
            self.tree.heading(c, text=t); self.tree.column(c, width=w, anchor="w")
        for k, col in STATUS_COLOR.items():
            self.tree.tag_configure(k, foreground=col)
        self.tree.tag_configure("onair", background="#2c3470")
        sb = ttk.Scrollbar(mid, orient="vertical", command=self.tree.yview); self.tree.configure(yscrollcommand=sb.set)
        self.tree.pack(side="left", fill="both", expand=True); sb.pack(side="right", fill="y")
        self.tree.bind("<<TreeviewSelect>>", lambda e: self._show_detail())

        det = ttk.Frame(r, style="Panel.TFrame", padding=8); det.pack(fill="x", padx=14, pady=4)
        self.detail = tk.Text(det, height=6, bg=PANEL, fg=FG, relief="flat", wrap="word", font=("TkFixedFont", 9), highlightthickness=0, padx=4)
        self.detail.pack(fill="x", side="left", expand=True); self.detail.configure(state="disabled")
        ttk.Button(det, text="Copy hashes", command=self.copy_hashes).pack(side="right", padx=(8, 0), anchor="n")

        bar = tk.Frame(r, bg=BG); bar.pack(fill="x", padx=14, pady=(2, 10))
        ttk.Button(bar, text="Update", command=lambda: self.refresh(network=True)).pack(side="left")
        ttk.Button(bar, text="Rescan files", command=lambda: self.refresh(network=False, rescan=True)).pack(side="left", padx=6)
        ttk.Button(bar, text="Settings...", command=self.settings).pack(side="left")
        ttk.Checkbutton(bar, text="Start ready shows automatically", variable=self.auto).pack(side="left", padx=14)
        self.status = ttk.Label(bar, text="", foreground=MUTED); self.status.pack(side="right")

    # ----- data refresh (worker thread) -----
    def refresh(self, network: bool = True, rescan: bool = False) -> None:
        if self.busy:
            return
        self.busy = True
        self.status.configure(text="Updating...")
        threading.Thread(target=self._work, args=(network,), daemon=True).start()

    def _work(self, network: bool) -> None:
        try:
            now = parse_utc(self.now_override) if self.now_override else datetime.now(timezone.utc)
            st = Station(self.cfg, now, refresh=network)
            a = _args(self.cfg, now=self.now_override)
            rows = cli._rows(a, self.cfg, st, 60)
            self.q.put(("ok", st, rows))
        except DataUnavailable as exc:
            self.q.put(("err", f"Data unavailable: {exc}"))
        except Exception as exc:  # noqa: BLE001  never kill the UI thread
            self.q.put(("err", f"{type(exc).__name__}: {exc}"))

    def _poll(self) -> None:
        try:
            while True:
                msg = self.q.get_nowait()
                if msg[0] == "ok":
                    _, self.station, self.rows = msg
                    self.snap_error = ""
                    self._render_rows()
                elif msg[0] == "err":
                    self.snap_error = msg[1]; self.status.configure(text=self.snap_error)
                elif msg[0] == "title":
                    self.status.configure(text=f"Running: {msg[1]}")
                elif msg[0] == "launch_done":
                    self.running = False
                    self.status.configure(text=f"Frontend exited ({msg[1]})")
                elif msg[0] == "launch_fail":
                    self.running = False
                    self.status.configure(text="")
                    messagebox.showwarning("Cannot start", msg[1])
                if msg[0] in ("ok", "err"):
                    self.busy = False
        except queue.Empty:
            pass
        self.root.after(200, self._poll)

    # ----- rendering -----
    def _render_rows(self) -> None:
        st = self.station
        self.conn.configure(text=("offline cache" if st.offline else "online") + ("  |  fallback schedule" if st.fallback else ""),
                            foreground="#ffb86b" if st.offline or st.fallback else "#6be59a")
        sel = self.tree.selection()[0] if self.tree.selection() else None
        self.tree.delete(*self.tree.get_children())
        for r in self.rows:
            tags = (r["requirements"]["status"],) + (("onair",) if r["on_air"] else ())
            when = "ON AIR" if r["on_air"] else cli._local_time(r["start"])
            self.tree.insert("", "end", iid=r["id"], values=(when, r.get("slot", ""), r["title"], cli.LABEL.get(r["requirements"]["status"], "?")), tags=tags)
        if sel and self.tree.exists(sel):
            self.tree.selection_set(sel)
        elif self.rows:
            self.tree.selection_set(self.rows[0]["id"])
        self.status.configure(text="")
        self._show_detail(); self._update_now()

    def _row(self, iid: str | None):
        return next((r for r in self.rows if r["id"] == iid), None)

    def _show_detail(self) -> None:
        sel = self.tree.selection()
        row = self._row(sel[0]) if sel else None
        self.detail.configure(state="normal"); self.detail.delete("1.0", "end")
        if row:
            self.detail.insert("1.0", requirement_text(row))
        self.detail.configure(state="disabled")
        self.btn_sel.configure(state="normal" if row and row["requirements"]["status"] == READY and not self.running else "disabled")

    def _now(self) -> datetime:
        return parse_utc(self.now_override) if self.now_override else datetime.now(timezone.utc)

    def _update_now(self) -> None:
        now = self._now()
        curs = [r for r in self.rows if parse_utc(r["start"]) <= now < parse_utc(r["end"])]
        cur = next((r for r in curs if r["requirements"]["status"] == READY), curs[0] if curs else None)
        nxt = next((r for r in self.rows if parse_utc(r["start"]) > now), None)
        if cur:
            left = int((parse_utc(cur["end"]) - now).total_seconds())
            self.now_title.configure(text=cur["title"])
            others = "".join(f"\n[{r['slot']}] {r['title']}  ({cli.LABEL.get(r['requirements']['status'])})" for r in curs if r is not cur)
            self.now_sub.configure(text=f"[{cur['slot']}]  {cli.LABEL.get(cur['requirements']['status'])}   |   ends in {_fmt_countdown(left)}{others}")
        else:
            self.now_title.configure(text="Nothing on air"); self.now_sub.configure(text="")
        if nxt:
            self.next_lbl.configure(text=f"Next: {nxt['title']}   in {_fmt_countdown(int((parse_utc(nxt['start']) - now).total_seconds()))}")
        else:
            self.next_lbl.configure(text="")
        ok = bool(cur) and cur["requirements"]["status"] == READY and not self.running
        self.btn_launch.configure(state="normal" if ok else "disabled")
        self.clock.configure(text=now.astimezone().strftime("%a %d %b  %H:%M:%S local"))
        self._cur = cur

    def _tick(self) -> None:
        if self.rows:
            self._update_now()
            now = self._now()
            if any(parse_utc(r["end"]) <= now for r in self.rows if r["on_air"]):
                self.refresh(network=False)               # the show changed
            elif self.station and int(now.timestamp()) % 300 == 0:
                self.refresh(network=True)
            cur = getattr(self, "_cur", None)
            if self.auto.get() and cur and cur["id"] not in self.launched and cur["requirements"]["status"] == READY and not self.running:
                self.launched.add(cur["id"]); self.launch("now")
        self.root.after(1000, self._tick)

    # ----- actions -----
    def copy_hashes(self) -> None:
        self.root.clipboard_clear(); self.root.clipboard_append(self.detail.get("1.0", "end").strip())
        self.status.configure(text="Copied")

    def launch_selected(self) -> None:
        sel = self.tree.selection()
        if sel:
            self.launch(sel[0])

    def launch(self, ref: str) -> None:
        if self.running or not self.station:
            return
        self.running = True
        self.status.configure(text="Starting...")
        self.btn_launch.configure(state="disabled"); self.btn_sel.configure(state="disabled")
        threading.Thread(target=self._launch_work, args=(ref,), daemon=True).start()

    def _launch_work(self, ref: str) -> None:
        a = _args(self.cfg, entry=ref, now=self.now_override, no_scan=True)
        try:
            code, info = cli._prepare(a, self.cfg, self.station)
            if code != cli.OK:
                self.q.put(("launch_fail", info.get("error") or f"Not ready: {cli.LABEL.get(info.get('status'))}")); return
            cmd = cli._command(a, self.cfg, info)
            self.q.put(("title", info["title"]))
            rc = subprocess.call(cmd)
            self.q.put(("launch_done", rc))
        except (ValueError, OSError) as exc:
            self.q.put(("launch_fail", str(exc)))

    def enter_town(self) -> None:
        """Export the broadcast (BSX*.bin + directory/dialogue) and boot the BS-X town with it."""
        if self.running:
            return
        self.running = True
        self.status.configure(text="Preparing the BS-X town...")
        threading.Thread(target=self._town_work, daemon=True).start()

    def _town_work(self) -> None:
        a = _args(self.cfg, now=self.now_override, no_scan=True, out=None, xml=None, lang="en", launch=True)
        try:
            self.q.put(("title", "BS-X town"))
            rc = cli.cmd_town(a, self.cfg)
            self.q.put(("launch_done", rc) if rc == cli.OK else ("launch_fail", "Could not prepare the BS-X town (see BIOS/core settings)."))
        except Exception as exc:  # noqa: BLE001
            self.q.put(("launch_fail", f"{type(exc).__name__}: {exc}"))

    def settings(self) -> None:
        d = tk.Toplevel(self.root); d.title("Settings"); d.configure(bg=BG); d.transient(self.root); d.grab_set()
        vars_ = {"system_dir": tk.StringVar(value=self.cfg.system_dir), "core_path": tk.StringVar(value=self.cfg.core_path),
                 "frontend": tk.StringVar(value=" ".join(self.cfg.frontend_command)), "base_url": tk.StringVar(value=self.cfg.base_url)}
        def row(i, label, var, pick=None):
            ttk.Label(d, text=label).grid(row=i, column=0, sticky="w", padx=10, pady=4)
            e = ttk.Entry(d, textvariable=var, width=60); e.grid(row=i, column=1, padx=4)
            if pick:
                ttk.Button(d, text="Browse", command=lambda: var.set(pick() or var.get())).grid(row=i, column=2, padx=6)
        row(0, "System/BIOS folder (BS-X.bin)", vars_["system_dir"], lambda: filedialog.askdirectory(parent=d))
        row(1, "Libretro core (Snes9x)", vars_["core_path"], lambda: filedialog.askopenfilename(parent=d))
        row(2, "Frontend command", vars_["frontend"])
        row(3, "Station URL", vars_["base_url"])
        ttk.Label(d, text="ROM folders (scanned locally, never uploaded)").grid(row=4, column=0, columnspan=3, sticky="w", padx=10, pady=(10, 2))
        lb = tk.Listbox(d, height=5, bg=PANEL, fg=FG, highlightthickness=0, selectbackground="#31449a")
        for p in self.cfg.rom_dirs:
            lb.insert("end", p)
        lb.grid(row=5, column=0, columnspan=2, sticky="ew", padx=10)
        side = ttk.Frame(d); side.grid(row=5, column=2, sticky="n")
        ttk.Button(side, text="Add...", command=lambda: (lambda p: lb.insert("end", p) if p else None)(filedialog.askdirectory(parent=d))).pack(fill="x", pady=2)
        ttk.Button(side, text="Remove", command=lambda: [lb.delete(i) for i in reversed(lb.curselection())]).pack(fill="x", pady=2)
        def save():
            import shlex
            self.cfg.system_dir, self.cfg.core_path = vars_["system_dir"].get().strip(), vars_["core_path"].get().strip()
            self.cfg.frontend_command = shlex.split(vars_["frontend"].get()) or ["retroarch"]
            self.cfg.base_url = vars_["base_url"].get().strip() or self.cfg.base_url
            self.cfg.rom_dirs = list(lb.get(0, "end"))
            self.cfg.bios_patches = patches.get()
            self.cfg.bios_translation = translation.get()
            self.cfg.save(); d.destroy(); self.refresh(network=True, rescan=True)
        patches = tk.BooleanVar(value=self.cfg.bios_patches)
        ttk.Checkbutton(d, text="BIOS text fixes (English for lines left in Japanese by known English BIOS dumps; your file is not changed)",
                        variable=patches).grid(row=6, column=0, columnspan=3, sticky="w", padx=10, pady=(8, 0))
        translation = tk.StringVar(value=self.cfg.bios_translation or "auto")
        tr = ttk.Frame(d); tr.grid(row=7, column=0, columnspan=3, sticky="w", padx=10, pady=(8, 0))
        ttk.Label(tr, text="English BIOS (fan translation):").pack(side="left")
        ttk.Combobox(tr, textvariable=translation, values=("auto", "on", "off"), state="readonly", width=6).pack(side="left", padx=6)
        ttk.Label(tr, text="auto = on for World, off for Japan. LuigiBlood's English + Anti-DRM patch (BS-X Project), "
                           "downloaded from its author's site for a Japanese BIOS; your file is not changed.",
                  wraplength=520).pack(side="left")
        ttk.Button(d, text="Save", style="Accent.TButton", command=save).grid(row=8, column=1, sticky="e", pady=12)
        ttk.Button(d, text="Cancel", command=d.destroy).grid(row=8, column=2, padx=6)


def run(cfg: Config, now_override: str | None = None, auto_close_ms: int | None = None) -> int:
    ok, err = available()
    if not ok:
        print(f"No graphical display available ({err}). Use the headless commands, e.g. `watch` or `schedule`.")
        return cli.E_USAGE
    root = tk.Tk()
    app = App(root, cfg, now_override)
    if auto_close_ms:
        root.after(auto_close_ms, root.destroy)
    root.mainloop()
    return 0
