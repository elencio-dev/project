#!/usr/bin/env python3
"""Gera internal/server/web/icons.svg (sprite) a partir do pacote npm lucide-static.

Uso: python3 scripts/build-icons.py <pasta lucide-static/package/icons>
O sprite é versionado; este script só reproduz/atualiza a lista de ícones.
"""
import pathlib
import re
import sys

ICONS = ["hard-drive", "trash-2", "refresh-cw", "shield-check", "triangle-alert", "check", "x",
         "package", "container", "folder-code", "info", "circle-check", "scan-search",
         "loader-circle", "list-checks", "circle-alert", "wind"]

src = pathlib.Path(sys.argv[1])
out = ['<svg xmlns="http://www.w3.org/2000/svg" style="display:none">']
for name in ICONS:
    body = (src / f"{name}.svg").read_text()
    inner = re.sub(r"\s+", " ", re.search(r"<svg[^>]*>(.*)</svg>", body, re.S).group(1).strip())
    out.append(f'<symbol id="{name}" viewBox="0 0 24 24">{inner}</symbol>')
out.append("</svg>")
dest = pathlib.Path(__file__).resolve().parent.parent / "internal/server/web/icons.svg"
dest.write_text("\n".join(out) + "\n")
print("ok:", dest, len(ICONS), "ícones")
