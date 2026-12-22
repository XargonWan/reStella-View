"""SatellaWave "Repository XML" (version 0.1) writer, so the same broadcast can be opened and edited in
LuigiBlood's SatellaWave (https://github.com/LuigiBlood/sat_wave, MIT) and exported there as BSX*-*.bin.

Attribute names and value formats follow SatellaWave's SaveBSXRepository/LoadBSXRepository.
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
        out.append(f"\t<channel {head}>")
        if isinstance(ch, bx.Message):
            out.append(f"\t\t<message>{_esc(ch.text)}</message>")
        elif isinstance(ch, bx.Town):
            npc = "".join("1" if f else "0" for f in ch.npc)
            out.append("\t\t<town " + _attrs(apu=ch.apu, radio=ch.radio, npc=npc, fountain=ch.fountain, season=ch.season) + " />")
        elif isinstance(ch, bx.Directory):
            out.append("\t\t<directory>")
            for fo in ch.folders:
                out.append("\t\t\t<folder " + _attrs(name=fo.name, message=fo.message, purpose=fo.purpose, type=fo.type, id=fo.id, mugshot=fo.mugshot) + ">")
                for item in fo.items:
                    a = _attrs(name=item.name, id=item.file_id, broadcast='1.3.0.0', lci='0000', timeout=10, type=bx.TYPE_FILE,
                               description=item.desc, usage=item.usage, price=f'{item.price:012d}', oneuse=str(item.oneuse).lower(), path='',
                               autostart=0, destination=0, home='false', streamed='false', month=1, day=1, starttime='00:00', endtime='23:59')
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
                        fo.items.append(bx.Item(int(e["id"]), e["name"], e["description"], e["usage"], int(e["price"]), boolean(e["oneuse"])))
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
