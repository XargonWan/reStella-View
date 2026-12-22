"""SatellaWave "Repository XML" (version 0.1) reader and writer, so the same broadcast can be opened and edited in
LuigiBlood's SatellaWave (https://github.com/LuigiBlood/sat_wave, MIT) and exported there as BSX*-*.bin.

Attribute names and value formats follow SatellaWave's SaveBSXRepository/LoadBSXRepository (pinned submodule
tools/satellawave). Two layers:

* parse_repository / write_repository: the full, field-preserving editorial model. The XML tree is kept as it is
  (patch and script channels, Event Plaza data, include files, unknown elements included), validated with the
  same rules and numeric ranges as SatellaWave, and every element or attribute SatellaWave would ignore is reported
  as an Issue instead of being dropped. write_repository reproduces SatellaWave's own XmlWriter output byte for byte.
  No referenced path is ever opened and no patch or script is executed.
* to_channels / from_xml / to_xml: the native subset the reStella exporters encode (bsx_export).
"""
from __future__ import annotations

from xml.sax.saxutils import quoteattr

from . import bsx_export as bx


def _attrs(**kw) -> str:
    return " ".join(f"{k}={quoteattr(str(v))}" for k, v in kw.items())


def to_xml(channels: list[bx.Channel]) -> str:
    out = ['<?xml version="1.0" encoding="utf-8"?>', '<bsx version="0.1">']
    def emit_file(f, indent, allow_children=True):
        a = _attrs(name=f.name, id=f.file_id, broadcast=f.number(), lci=f"{f.lci:04X}", timeout=f.timeout, type=f.type,
                   description=f.desc, usage="", price="000000000000", oneuse="false", path=f.path,
                   autostart=f.autostart, destination=f.dest, home=str(f.at_home).lower(), streamed=str(f.streamed).lower(),
                   month=f.month, day=f.day, starttime=f"{f.start[0]:02d}:{f.start[1]:02d}", endtime=f"{f.end[0]:02d}:{f.end[1]:02d}")
        if f.includes:
            if not allow_children:
                raise ValueError('Nested include files are unsupported')
            out.append(f'{indent}<file {a}>')
            for included in f.includes:
                emit_file(included, indent + '\t', False)
            out.append(f'{indent}</file>')
        else:
            out.append(f'{indent}<file {a} />')
    for ch in channels:
        head = _attrs(name=ch.name, broadcast=ch.number(), lci=f"{ch.lci:04X}", timeout=ch.timeout, type=ch.type)
        if type(ch) is bx.Channel:                           # time channels: no content, self-closed like SatellaWave
            out.append(f"\t<channel {head} />")
            continue
        out.append(f"\t<channel {head}>")
        if isinstance(ch, bx.Message):
            out.append(f"\t\t<message>{_esc(ch.text)}</message>")
        elif isinstance(ch, bx.Town):
            npc = "".join("1" if f else "0" for f in ch.npc)
            out.append("\t\t<town " + _attrs(apu=ch.apu, radio=ch.radio, npc=npc, fountain=ch.fountain, season=ch.season) + " />")
        elif isinstance(ch, bx.Directory):
            out.append("\t\t<directory>")
            for fo in ch.folders:
                fa = _attrs(name=fo.name, message=fo.message, purpose=fo.purpose, type=fo.type, id=fo.id, mugshot=fo.mugshot)
                if not fo.items and not fo.files:            # SatellaWave's XmlWriter self-closes an empty folder
                    out.append(f"\t\t\t<folder {fa} />")
                    continue
                out.append(f"\t\t\t<folder {fa}>")
                for item in fo.items:
                    a = _attrs(name=item.name, id=item.file_id, broadcast=bx.Channel.number(item), lci=f"{item.lci:04X}",
                               timeout=item.timeout, type=bx.TYPE_FILE, description=item.desc, usage=item.usage,
                               price=f'{item.price:012d}', oneuse=str(item.oneuse).lower(), path='',
                               autostart=item.autostart, destination=item.dest, home='false', streamed='false', month=1, day=1, starttime='00:00', endtime='23:59')
                    out.append(f'\t\t\t\t<file {a} />')
                for f in fo.files:
                    emit_file(f, '\t'*4)
                out.append("\t\t\t</folder>")
            if ch.expansions:
                raise ValueError("Raw expansion chunks cannot be represented in SatellaWave XML")
            for plaza in ch.plazas:
                out.append("\t\t\t" + plaza)
            out.append("\t\t</directory>")
        out.append("\t</channel>")
    out.append("</bsx>")
    return "\n".join(out) + "\n"


def _esc(s: str) -> str:
    return s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def from_xml(xml: str) -> list[bx.Channel]:
    """Parse supported repository snapshots without opening any referenced files.

    Reject unsupported structures rather than silently losing native fields.
    Paths remain untrusted metadata until explicitly resolved by the caller.
    """
    import xml.etree.ElementTree as ET

    if "<!DOCTYPE" in xml.upper() or "<!ENTITY" in xml.upper():
        raise ValueError("DTD and entities are not supported")
    root = ET.fromstring(xml)
    if root.tag != "bsx" or root.attrib != {"version": "0.1"}:
        raise ValueError("Unsupported repository format")

    def fields(node, names):
        if set(node.attrib) != set(names.split()):
            raise ValueError(f"Unsupported attributes on {node.tag}")
        return node.attrib

    def head(a):
        parts = [int(x) for x in a["broadcast"].split(".")]
        if len(parts) != 4 or any(not 0 <= x <= 255 for x in parts):
            raise ValueError("Invalid broadcast number")
        return dict(service=parts[0]*256+parts[1], program=parts[2]*256+parts[3],
                    name=a["name"], lci=int(a["lci"], 16), timeout=int(a["timeout"]))

    def boolean(value):
        if value.lower() not in ("true", "false"):
            raise ValueError("Invalid boolean")
        return value.lower() == "true"

    def clock(value):
        h, m = map(int, value.split(":"))
        if not (0 <= h < 24 and 0 <= m < 60):
            raise ValueError("Invalid time")
        return h, m

    def parse_file(entry, allow_children=True):
        if entry.tag != "file" or (len(entry) and not allow_children):
            raise ValueError("Unsupported file entry")
        e = fields(entry, "name id broadcast lci timeout type description usage price oneuse path autostart destination home streamed month day starttime endtime")
        if int(e["type"]) != bx.TYPE_FILE:
            raise ValueError("Unsupported file type")
        return bx.File(**head(e), file_id=int(e["id"]), desc=e["description"], path=e["path"],
                       autostart=int(e["autostart"]), dest=int(e["destination"]), month=int(e["month"]),
                       day=int(e["day"]), start=clock(e["starttime"]), end=clock(e["endtime"]),
                       at_home=boolean(e["home"]), streamed=boolean(e["streamed"]),
                       includes=[parse_file(child, False) for child in entry])

    result = []
    for node in root:
        if node.tag == "channel" and not len(node) and node.get("type") == str(bx.TYPE_NONE):
            result.append(bx.Channel(**head(fields(node, "name broadcast lci timeout type"))))   # time channels
            continue
        if node.tag != "channel" or len(node) != 1:
            raise ValueError("Unsupported channel structure")
        a = fields(node, "name broadcast lci timeout type")
        h = head(a)
        child = node[0]
        kind = int(a["type"])
        if kind == bx.TYPE_MESSAGE and child.tag == "message" and not len(child) and not child.attrib:
            result.append(bx.Message(**h, text=child.text or ""))
        elif kind == bx.TYPE_TOWN and child.tag == "town" and not len(child):
            t = fields(child, "apu radio npc fountain season")
            if len(t["npc"]) != 64 or set(t["npc"]) - {"0", "1"}:
                raise ValueError("Invalid NPC flags")
            result.append(bx.Town(**h, apu=int(t["apu"]), radio=int(t["radio"]),
                                  npc=[x == "1" for x in t["npc"]], fountain=int(t["fountain"]), season=int(t["season"])))
        elif kind == bx.TYPE_DIRECTORY and child.tag == "directory" and not child.attrib:
            directory = bx.Directory(**h)
            for folder in child:
                if folder.tag == "eventplaza":
                    directory.plazas.append(ET.tostring(folder, encoding="unicode").strip())
                    continue
                if folder.tag != "folder":
                    raise ValueError("Unsupported directory entry")
                v = fields(folder, "name message purpose type id mugshot")
                fo = bx.Folder(name=v["name"], message=v["message"], purpose=int(v["purpose"]),
                               type=int(v["type"]), id=int(v["id"]), mugshot=int(v["mugshot"]))
                if fo.purpose not in (0, 1):
                    raise ValueError("Unsupported folder purpose")
                for entry in folder:
                    if entry.tag != "file" or (fo.purpose == 1 and len(entry)):
                        raise ValueError("Unsupported file entry")
                    e = fields(entry, "name id broadcast lci timeout type description usage price oneuse path autostart destination home streamed month day starttime endtime")
                    if int(e["type"]) != bx.TYPE_FILE:
                        raise ValueError("Unsupported file type")
                    if fo.purpose == 1:
                        h = head(e)
                        fo.items.append(bx.Item(int(e["id"]), e["name"], e["description"], e["usage"], int(e["price"]),
                                                boolean(e["oneuse"]), service=h["service"], program=h["program"],
                                                lci=h["lci"], timeout=h["timeout"], autostart=int(e["autostart"]),
                                                dest=int(e["destination"])))
                    else:
                        fo.files.append(parse_file(entry))
                directory.folders.append(fo)
            result.append(directory)
        else:
            raise ValueError(f"Unsupported channel type {kind}: {child.tag}")
    return result


def read_editor_snapshot(xml: str):
    """Preserve the complete XML tree for editorial round trips.

    This is not a native broadcast model: unsupported channels must still
    be rejected by from_xml before binary export. No paths are opened.
    """
    import xml.etree.ElementTree as ET

    if "<!DOCTYPE" in xml.upper() or "<!ENTITY" in xml.upper():
        raise ValueError("DTD and entities are not supported")
    root = ET.fromstring(xml)
    if root.tag != "bsx" or root.get("version") != "0.1":
        raise ValueError("Unsupported repository format")
    return root


def write_editor_snapshot(root) -> str:
    """Serialize an editorial tree, including unported native extensions."""
    import xml.etree.ElementTree as ET

    if root.tag != "bsx" or root.get("version") != "0.1":
        raise ValueError("Unsupported repository format")
    return ET.tostring(root, encoding="unicode", xml_declaration=True) + "\n"


# ---------------------------------------------------------------------------------------------------------------
# Full repository model (field preserving)

import re as _re
from dataclasses import dataclass as _dataclass
from typing import Any as _Any

FILE_ATTRS = ("name id broadcast lci timeout type description usage price oneuse path autostart destination home "
              "streamed month day starttime endtime").split()
CHANNEL_ATTRS = ("name", "broadcast", "lci", "timeout", "type")
FOLDER_ATTRS = ("name", "message", "purpose", "type", "id", "mugshot")
TOWN_ATTRS = ("apu", "radio", "npc", "fountain", "season")
PLAZA_CHILDREN = ("palette", "map", "animation", "tiles", "tileset", "collisions", "door")
# Elements SatellaWave always writes with WriteString, so an empty one is <x></x> and never <x />.
_STRING_ELEMENTS = {"message", "palette", "map", "tiles", "tileset", "collisions", "door"}
_CHANNEL_TYPE = {"": bx.TYPE_NONE, "message": bx.TYPE_MESSAGE, "town": bx.TYPE_TOWN, "directory": bx.TYPE_DIRECTORY,
                 "patch": bx.TYPE_PATCH}
_OCTETS = _re.compile(r"^(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)$")
_B64 = _re.compile(r"^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$")
RESERVED_LCI = 0x0124      # the channel map (BSX0124-0.bin) is written by the exporter itself


@_dataclass(frozen=True)
class Issue:
    level: str      # "error": SatellaWave or the BS-X would reject it; "unsupported": SatellaWave would drop or
    where: str      # ignore it (kept here, reported); "warning": accepted but probably not what was meant
    message: str

    def __str__(self) -> str:
        return f"{self.level}: {self.where}: {self.message}"


@_dataclass
class Repository:
    root: "_Any"            # xml.etree.ElementTree.Element, the complete tree
    issues: list

    @property
    def errors(self) -> list:
        return [i for i in self.issues if i.level == "error"]


def _safe_tree(xml: str):
    import xml.etree.ElementTree as ET
    if "<!DOCTYPE" in xml.upper() or "<!ENTITY" in xml.upper():
        raise ValueError("DTD and entities are not supported")
    parser = ET.XMLParser(target=ET.TreeBuilder(insert_comments=True, insert_pis=True))
    root = ET.fromstring(xml.lstrip("\ufeff"), parser=parser)
    if root.tag != "bsx" or root.get("version") != "0.1":
        raise ValueError("Unsupported repository format")
    return root


def parse_repository(xml: str) -> Repository:
    """Parse and validate a SatellaWave repository without losing anything. Raises ValueError only for XML that is
    not a repository at all (malformed, DTD/entities, wrong root); everything else becomes an Issue."""
    root = _safe_tree(xml)
    return Repository(root, validate(root))


def channel_kind(ch) -> str:
    """'' (time/plain channel), 'message', 'town', 'directory', 'patch' or the unknown child tag."""
    kids = [c for c in ch if isinstance(c.tag, str)]
    return kids[0].tag if kids else ""


def validate(root) -> list:
    out: list[Issue] = []
    lcis: dict[int, str] = {}
    numbers: dict[str, str] = {}

    def err(where, msg, level="error"):
        out.append(Issue(level, where, msg))

    def extra(node, where, allowed):
        for k in node.attrib:
            if k not in allowed:
                err(where, f"attribute {k!r} is not read by SatellaWave (kept, but it will drop it)", "unsupported")

    def need(node, where, names):
        miss = [n for n in names if n not in node.attrib]
        if miss:
            err(where, f"missing attribute(s) {', '.join(miss)} (SatellaWave fails to load it)")
        return not miss

    def number(node, where, attr, lo, hi):
        v = node.get(attr, "")
        if not _re.fullmatch(r"[0-9]+", v) or not lo <= int(v) <= hi:
            err(where, f"{attr}={v!r} must be an integer in {lo}..{hi}")
            return None
        return int(v)

    def text_only(node, where):
        for c in node:
            err(where, f"unexpected <{c.tag if isinstance(c.tag, str) else 'comment'}> (SatellaWave ignores it)",
                "unsupported")

    def comments(node, where):
        if not isinstance(node.tag, str):
            err(where, "comment or processing instruction: SatellaWave drops it on save", "unsupported")
            return True
        return False

    def head(node, where, file_entry=False):
        if not _OCTETS.match(node.get("broadcast", "")):
            err(where, f"broadcast={node.get('broadcast')!r} must be four numbers 0..255 (a.b.c.d)")
        if not _re.fullmatch(r"[0-9a-fA-F]{4}", node.get("lci", "")):
            err(where, f"lci={node.get('lci')!r} must be four hex digits")
        else:
            lci = int(node.get("lci"), 16)
            if lci == RESERVED_LCI:
                err(where, "LCI 0124 is the channel map and cannot carry a channel")
            elif lci != 0 and lci in lcis:
                err(where, f"LCI {lci:04X} is already used by {lcis[lci]}")
            elif lci != 0:
                lcis[lci] = where
        number(node, where, "timeout", 0, 0xFFFF)
        b = node.get("broadcast", "")
        if _OCTETS.match(b) and not (file_entry and node.get("lci") == "0000"):
            if b in numbers:
                err(where, f"broadcast number {b} is already used by {numbers[b]}", "warning")
            else:
                numbers[b] = where

    def file_entry(node, where, shop, depth):
        if comments(node, where):
            return
        if node.tag != "file":
            err(where, f"<{node.tag}> inside a folder: SatellaWave reads it as a file and fails", "error")
            return
        if not need(node, where, [a for a in FILE_ATTRS if a != "type"]):
            return
        extra(node, where, FILE_ATTRS)
        head(node, where, file_entry=True)
        if node.get("type", str(bx.TYPE_FILE)) != str(bx.TYPE_FILE):
            err(where, f"type={node.get('type')!r}: SatellaWave always saves file entries as type 5", "warning")
        number(node, where, "id", 0, 255)
        if not _re.fullmatch(r"[0-9]{12}", node.get("price")):
            err(where, "price must be exactly 12 digits")
        for b in ("oneuse", "home", "streamed"):
            if node.get(b) not in ("true", "false"):
                err(where, f"{b}={node.get(b)!r} must be true or false")
        number(node, where, "autostart", 0, 3)
        number(node, where, "destination", 0, 3)
        number(node, where, "month", 1, 12)
        number(node, where, "day", 1, 31)
        for t in ("starttime", "endtime"):
            if not _re.fullmatch(r"(2[0-3]|[01][0-9]):[0-5][0-9]", node.get(t)):
                err(where, f"{t}={node.get(t)!r} must be HH:MM")
        if not shop and not depth and node.get("broadcast", "").endswith(".0.0") and _OCTETS.match(node.get("broadcast")):
            err(where, "program number 0 is never listed by the BS-X BIOS", "warning")
        name = node.get("name", "")
        if len(bx.sjis(name)) > 20:
            err(where, "name longer than 20 Shift-JIS bytes is cut by the exporters", "warning")
        kids = [c for c in node]
        if kids and (shop or depth):
            err(where, "include files are only allowed one level under a download file")
        for i, c in enumerate(kids):
            file_entry(c, f"{where}/include[{i}]", shop, depth + 1)

    for ci, ch in enumerate(root):
        where = f"channel[{ci}]"
        if comments(ch, where):
            continue
        if ch.tag != "channel":
            err(where, f"<{ch.tag}> at top level: SatellaWave ignores it", "unsupported")
            continue
        where = f"channel[{ci}] {ch.get('name', '')!r}"
        if not need(ch, where, ("name", "broadcast", "lci", "timeout")):
            continue
        extra(ch, where, CHANNEL_ATTRS)
        head(ch, where)
        kind = channel_kind(ch)
        if kind not in _CHANNEL_TYPE:
            err(where, f"unknown channel content <{kind}>: SatellaWave loads it as a plain channel and drops it",
                "unsupported")
            continue
        if ch.get("type") is not None and ch.get("type") != str(_CHANNEL_TYPE[kind]):
            err(where, f"type={ch.get('type')!r} but the content is <{kind or 'none'}>; SatellaWave saves "
                       f"type {_CHANNEL_TYPE[kind]}", "warning")
        kids = [c for c in ch]
        for extra_child in kids[1:]:
            err(where, f"extra <{extra_child.tag if isinstance(extra_child.tag, str) else 'comment'}>: "
                       "SatellaWave reads only the first child", "unsupported")
        if not kids:
            continue
        body = kids[0]
        if kind == "message":
            extra(body, where, ())
            text_only(body, where)
            if len(bx.sjis(body.text or "")) > 99:
                err(where, "welcome text longer than 99 Shift-JIS bytes is wrapped/cut", "warning")
        elif kind == "town":
            if not need(body, where, TOWN_ATTRS):
                continue
            extra(body, where, TOWN_ATTRS)
            text_only(body, where)
            number(body, where, "apu", 0, 3)
            number(body, where, "radio", 0, 3)
            if body.get("fountain") != "":     # SatellaWave's regex accepts an empty fountain, then fails to convert
                number(body, where, "fountain", 0, 12)
            else:
                err(where, "fountain must be 0..12")
            number(body, where, "season", 0, 4)
            if not _re.fullmatch(r"[01]{64}", body.get("npc")):
                err(where, "npc must be 64 characters 0/1")
        elif kind == "patch":
            extra(body, where, ("patchType", "fileType", "filePath"))
            text_only(body, where)
            pt = body.get("patchType")
            if pt not in ("0", "1"):
                err(where, f"patchType={pt!r} must be 0 (latest BS-X update) or 1 (file)")
            elif pt == "1" and (body.get("fileType") != "1" or body.get("filePath") is None):
                err(where, "patchType 1 needs fileType=\"1\" and filePath")
        elif kind == "directory":
            extra(body, where, ())
            for fi, fo in enumerate(body):
                fw = f"{where}/entry[{fi}]"
                if comments(fo, fw):
                    continue
                if fo.tag == "folder":
                    fw = f"{where}/folder[{fi}] {fo.get('name', '')!r}"
                    if not need(fo, fw, FOLDER_ATTRS):
                        continue
                    extra(fo, fw, FOLDER_ATTRS)
                    purpose = number(fo, fw, "purpose", 0, 1)
                    number(fo, fw, "type", 0, 1)
                    number(fo, fw, "id", 0, 255)
                    number(fo, fw, "mugshot", 0, 255)
                    if len(bx.sjis(fo.get("name"))) > 20:
                        err(fw, "folder name longer than 20 Shift-JIS bytes is cut", "warning")
                    entries = [c for c in fo if isinstance(c.tag, str)]
                    if len(entries) > 255:
                        err(fw, "more than 255 entries in a folder")
                    for i, f in enumerate(fo):
                        file_entry(f, f"{fw}/file[{i}] {f.get('name', '')!r}", purpose == 1, 0)
                elif fo.tag == "eventplaza":
                    extra(fo, fw, ("name",))
                    for c in fo:
                        if not isinstance(c.tag, str) or c.tag not in PLAZA_CHILDREN:
                            err(fw, f"<{c.tag if isinstance(c.tag, str) else 'comment'}> is not an Event Plaza field",
                                "unsupported")
                        elif c.tag in ("palette", "tiles", "tileset", "collisions") and not _B64.match(c.text or ""):
                            err(fw, f"<{c.tag}> must be base64")
                        elif c.tag == "map" and not _re.fullmatch(r"[0-9a-fA-F]{112}", c.text or ""):
                            err(fw, "<map> must be 112 hex digits")
                        elif c.tag == "door" and not _re.fullmatch(r"[01]{28}", c.text or ""):
                            err(fw, "<door> must be 28 characters 0/1")
                elif fo.tag == "script":
                    extra(fo, fw, ("fileType", "filePath"))
                    text_only(fo, fw)
                    if fo.get("fileType") != "1" or fo.get("filePath") is None:
                        err(fw, "script needs fileType=\"1\" and filePath")
                else:
                    err(fw, f"<{fo.tag}> in a directory: SatellaWave ignores it", "unsupported")
        else:
            extra(body, where, ())
    return out


def _xa(v: str) -> str:
    """Attribute escaping of .NET XmlWriter (what SatellaWave writes)."""
    return (v.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace('"', "&quot;")
            .replace("\n", "&#xA;").replace("\r", "&#xD;").replace("\t", "&#x9;"))


def _xt(v: str) -> str:
    return v.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;").replace("\r", "&#xD;")


def write_repository(root, upstream_bytes: bool = False):
    """Serialize the complete tree exactly like SatellaWave's SaveBSXRepository (tab indent, attribute order kept).
    upstream_bytes=True returns the same bytes SatellaWave writes (UTF-8 BOM, no final newline)."""
    if root.tag != "bsx" or root.get("version") != "0.1":
        raise ValueError("Unsupported repository format")
    out = ['<?xml version="1.0" encoding="utf-8"?>']

    def emit(node, depth):
        pad = "\t" * depth
        if not isinstance(node.tag, str):          # comments/PIs are kept in our files (reported as unsupported)
            out.append(f"{pad}<!--{node.text or ''}-->" if node.tag.__name__ == "Comment" else
                       f"{pad}<?{node.text or ''}?>")
            return
        attrs = "".join(f' {k}="{_xa(v)}"' for k, v in node.attrib.items())
        kids = list(node)
        if kids:
            out.append(f"{pad}<{node.tag}{attrs}>")
            for c in kids:
                emit(c, depth + 1)
            out.append(f"{pad}</{node.tag}>")
        elif node.tag in _STRING_ELEMENTS or (node.text or "").strip():
            out.append(f"{pad}<{node.tag}{attrs}>{_xt(node.text or '')}</{node.tag}>")
        else:
            out.append(f"{pad}<{node.tag}{attrs} />")
    emit(root, 0)
    text = "\n".join(out)
    return ("\ufeff" + text).encode("utf-8") if upstream_bytes else text + "\n"


def to_channels(repo: Repository, base_dir: str | None = None) -> list[bx.Channel]:
    """The native subset for bsx_export. Raises ValueError naming every structure the reStella exporters cannot
    encode yet (patch and script channels, unknown content), so nothing is silently left out of a broadcast."""
    import copy
    import os
    if repo.errors:
        raise ValueError("invalid repository:\n" + "\n".join(map(str, repo.errors)))
    blockers = [str(i) for i in repo.issues if i.level == "unsupported"]
    root = copy.deepcopy(repo.root)
    for ci, ch in enumerate(list(root)):
        if not isinstance(ch.tag, str):
            root.remove(ch)
            continue
        kind = channel_kind(ch)
        if kind == "patch":
            blockers.append(f"channel[{ci}] {ch.get('name')!r}: patch channels are preserved but not exported by reStella")
        for s in ch.iter("script"):
            blockers.append(f"channel[{ci}] {ch.get('name')!r}: script expansions are preserved but not exported by reStella")
        ch.set("type", str(_CHANNEL_TYPE.get(kind, 0)))
    if blockers:
        raise ValueError("not exportable by reStella:\n" + "\n".join(blockers))
    for f in root.iter("file"):
        if base_dir and f.get("path") and not os.path.isabs(f.get("path")):
            f.set("path", os.path.join(base_dir, f.get("path")))
    channels = from_xml(write_repository(root))
    return channels


def redact_paths(root, replace=lambda path: ""):
    """Copy of the tree with every local path (file path, patch/script filePath) replaced: for anything shared."""
    import copy
    root = copy.deepcopy(root)
    for node in root.iter():
        for attr in ("path", "filePath"):
            if node.get(attr):
                node.set(attr, replace(node.get(attr)))
    return root


def local_paths(root) -> list[str]:
    return [v for n in root.iter() for a in ("path", "filePath") if (v := n.get(a))]


def entities(root) -> dict:
    """Stable keys for diffing: channels by LCI (time channels by broadcast number), folders by (type, id),
    file entries by LCI (shop items, LCI 0000, by item id). Value: (element, readable label)."""
    out = {}

    def put(key, node, label):
        n, k = 1, key
        while k in out:
            n += 1; k = f"{key}#{n}"
        out[k] = (node, label)
        return k

    for ch in root:
        if not isinstance(ch.tag, str) or ch.tag != "channel":
            continue
        lci = (ch.get("lci") or "").upper()
        ck = put(f"channel:{lci}" if lci != "0000" else f"channel:@{ch.get('broadcast')}", ch, f"channel {ch.get('name')!r}")
        body = next((c for c in ch if isinstance(c.tag, str)), None)
        if body is None:
            continue
        put(f"{ck}/{body.tag}", body, f"{ch.get('name')!r} <{body.tag}>")
        for fo in body if body.tag == "directory" else ():
            if not isinstance(fo.tag, str):
                continue
            if fo.tag == "folder":
                fk = put(f"folder:{fo.get('type')}.{fo.get('id')}", fo, f"folder {fo.get('name')!r}")
            else:
                fk = put(f"{ck}/{fo.tag}", fo, f"<{fo.tag}>")
                for sub in fo.iter():
                    if sub is not fo and isinstance(sub.tag, str) and sub.tag in PLAZA_CHILDREN:
                        put(f"{fk}/{sub.tag}", sub, f"<{fo.tag}> <{sub.tag}>")
                continue
            for f in fo:
                if not isinstance(f.tag, str):
                    continue
                key = f"file:{f.get('lci', '').upper()}" if f.get("lci", "0000") != "0000" else f"{fk}/item:{f.get('id')}"
                k = put(key, f, f"file {f.get('name')!r}")
                for inc in f:
                    if isinstance(inc.tag, str):
                        put(f"file:{inc.get('lci', '').upper()}" if inc.get("lci", "0000") != "0000" else f"{k}/include",
                            inc, f"include {inc.get('name')!r} of {f.get('name')!r}")
    return out


@_dataclass(frozen=True)
class Change:
    key: str
    label: str
    field: str          # attribute name, "text", "added" or "removed"
    old: object
    new: object

    def __str__(self) -> str:
        if self.field in ("added", "removed"):
            return f"{self.field}: {self.label}"
        return f"changed {self.label}: {self.field} {self.old!r} -> {self.new!r}"


def diff_repositories(base, edited) -> list:
    """Every difference between two trees, field by field (paths included: callers redact before printing)."""
    a, b = entities(base), entities(edited)
    out = []
    for k, (node, label) in a.items():
        if k not in b:
            out.append(Change(k, label, "removed", None, None))
    for k, (node, label) in b.items():
        if k not in a:
            out.append(Change(k, label, "added", None, None))
            continue
        old = a[k][0]
        for attr in dict.fromkeys(list(old.attrib) + list(node.attrib)):
            if old.get(attr) != node.get(attr):
                out.append(Change(k, label, attr, old.get(attr), node.get(attr)))
        if (old.text or "").strip("\n\t") != (node.text or "").strip("\n\t") and not len(node):
            out.append(Change(k, label, "text", old.text or "", node.text or ""))
        if node.tag == "animation" and [ET_str(x) for x in old] != [ET_str(x) for x in node]:
            out.append(Change(k, label, "frames", len(old), len(node)))
    return out


def ET_str(node) -> str:
    import xml.etree.ElementTree as ET
    return ET.tostring(node, encoding="unicode")


# ---------------------------------------------------------------------------------------------------------------
# reStella sidecar: what a snapshot XML means in the weekly schedule (not a SatellaWave extension)

SIDECAR_FORMAT = "restella-satellawave-sidecar/1"


def build_sidecar(channels: list, rows: list, station: dict, variant, tz_offset_minutes: int, now_utc: str) -> dict:
    """Map each exported download file (by LCI) to the schedule entry and catalog id it came from.

    The sidecar stays on the user's machine next to the XML: it holds the exported XML (with local paths) so an
    edited copy can be diffed field by field. Nothing in it is ever published; the importer writes only events."""
    from .resolve import materialize
    by_path = {}
    for r in rows:
        files = (r.get("requirements") or {}).get("files") or []
        if files:
            by_path[str(materialize(files[0]))] = (r, files[0])
    slots = {}
    for sl in station.get("slots") or []:
        kind = 0 if sl.get("kind", "building") == "building" else 1
        slots[f"{kind}.{sl.get('building_id', 2)}"] = sl["id"]
    entries = {}
    for ch in channels:
        for fo in getattr(ch, "folders", []):
            for f in fo.files:
                r, info = by_path.get(f.path, (None, None))
                if r is None:
                    continue
                entries[f"{f.lci:04X}"] = {"content_id": r["content_id"], "sha256": info.get("sha256"),
                                           "slot": r.get("slot"), "start": r["start"], "end": r["end"],
                                           "title": r.get("title"), "entry_id": r.get("id")}
    return {"format": SIDECAR_FORMAT, "variant": variant, "exported_at": now_utc,
            "tz_offset_minutes": tz_offset_minutes, "slots": slots, "files": entries, "xml": to_xml(channels)}
