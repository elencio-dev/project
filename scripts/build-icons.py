#!/usr/bin/env python3
"""Gera internal/web/static/icons.svg (sprite) a partir do pacote npm lucide-static.

Uso: python3 scripts/build-icons.py <pasta lucide-static/icons>
O resultado é versionado; este script só existe para reproduzir/atualizar a lista.
"""
import re, sys, pathlib

ICONS = ["check", "trash-2", "plus", "file-text", "mail", "copy", "arrow-left", "arrow-right",
         "calculator", "clock", "shield-check", "send", "circle-alert", "receipt", "log-out",
         "log-in", "scale", "banknote", "lock", "chevron-down", "inbox", "percent",
         "calendar-clock", "bell", "zap", "check-check", "user-plus", "wallet"]

src = pathlib.Path(sys.argv[1])
out = ['<svg xmlns="http://www.w3.org/2000/svg" style="display:none">']
for name in ICONS:
    body = (src / f"{name}.svg").read_text()
    inner = re.search(r"<svg[^>]*>(.*)</svg>", body, re.S).group(1).strip()
    inner = re.sub(r"\s+", " ", inner)
    out.append(f'<symbol id="{name}" viewBox="0 0 24 24">{inner}</symbol>')
out.append("</svg>")
dest = pathlib.Path(__file__).resolve().parent.parent / "internal/web/static/icons.svg"
dest.write_text("\n".join(out) + "\n")
print("ok:", dest, len(ICONS), "ícones")
