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
                    a = _attrs(name=f.name, id=f.file_id, broadcast=f.number(), lci=f"{f.lci:04X}", timeout=f.timeout, type=f.type,
                               description=f.desc, usage="", price="000000000000", oneuse="false", path=f.path,
                               autostart=f.autostart, destination=f.dest, home=str(f.at_home).lower(), streamed=str(f.streamed).lower(),
                               month=f.month, day=f.day, starttime=f"{f.start[0]:02d}:{f.start[1]:02d}", endtime=f"{f.end[0]:02d}:{f.end[1]:02d}")
                    out.append(f"\t\t\t\t<file {a} />")
                out.append("\t\t\t</folder>")
            out.append("\t\t</directory>")
        out.append("\t</channel>")
    out.append("</bsx>")
    return "\n".join(out) + "\n"


def _esc(s: str) -> str:
    return s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
