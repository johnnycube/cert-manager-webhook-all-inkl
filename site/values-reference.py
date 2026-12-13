#!/usr/bin/env python3
"""Compares content/docs/helm-values.md with the chart: values.yaml and values.schema.json in deploy/helm.

Every value has a row with its default, and no row is left over. A default that is too long for the table is
the word "below" and stands in a YAML block on the page. shared/check.sh runs this through check-extra.sh. It needs nothing
but Python: the reader for YAML knows as much of it as the two texts use, and stops at everything else.
"""

import json
import pathlib
import re
import sys

SITE = pathlib.Path(__file__).resolve().parent
PAGE = SITE / "content/docs/helm-values.md"
CHART = SITE.parent / "deploy/helm"


def scalar(text: str):
    """One value: a word, a number, a quoted string, or a list or map in one line."""
    text = text.strip()
    if text.startswith("[") and text.endswith("]"):
        return [scalar(part) for part in text[1:-1].split(",") if part.strip()]
    if text.startswith("{") and text.endswith("}"):
        pairs = (part.split(":", 1) for part in text[1:-1].split(",") if part.strip())
        return {key.strip(): scalar(value) for key, value in pairs}
    if re.fullmatch(r'"[^"\\]*"', text):
        return text[1:-1]
    if text in ("true", "false"):
        return text == "true"
    if re.fullmatch(r"\d+", text):
        return int(text)
    if re.fullmatch(r"[\w./-]+", text):
        return text
    sys.exit(f"values-reference.py: cannot read this value: {text!r}")


def yaml(text: str) -> dict:
    """Maps in block style, two spaces a level."""
    root: dict = {}
    levels = [root]
    for line in text.splitlines():
        line = re.sub(r"(^|\s)#.*$", "", line).rstrip()
        if not line:
            continue
        match = re.fullmatch(r"((?:  )*)([\w-]+):(.*)", line)
        depth = len(match[1]) // 2 if match else len(levels)
        if depth >= len(levels):
            sys.exit(f"values-reference.py: cannot read this line of YAML: {line!r}")
        del levels[depth + 1 :]
        if match[3].strip():
            levels[-1][match[2]] = scalar(match[3])
        else:
            levels[-1][match[2]] = {}
            levels.append(levels[-1][match[2]])
    return root


def leaves(schema: dict, values: dict, path: str = "") -> dict:
    """Path -> default of every value. A value without a default is None."""
    out = {}
    unknown = set(values) - set(schema["properties"])
    if unknown:
        sys.exit(f"values-reference.py: not in the schema: {path}{', '.join(sorted(unknown))}")
    for key, node in schema["properties"].items():
        if not path and key == "global":  # Helm's own
            continue
        if "properties" in node:
            out |= leaves(node, values.get(key, {}), f"{path}{key}.")
            continue
        out[path + key] = values.get(key)
    return out


def main() -> None:
    chart = leaves(json.loads((CHART / "values.schema.json").read_text()), yaml((CHART / "values.yaml").read_text()))
    page = PAGE.read_text()
    below: dict = {}
    for block in re.findall(r"^```yaml\n(.*?)^```", page, re.S | re.M):
        below |= yaml(block)
    table = page.split("## Values\n", 1)[1].split("\n## ", 1)[0]
    rows = {}
    for name, default in re.findall(r"^\| `([^`]+)` \| ([^|]+) \|", table, re.M):
        if default == "not set":
            value = None
        elif default.startswith("[below]"):
            value = below.get(name)
        else:
            value = scalar(default.strip("`"))
        rows[name] = value

    bad = [f"not on the page: {name}" for name in chart if name not in rows]
    bad += [f"not in the chart: {name}" for name in rows if name not in chart]
    bad += [f"{name}: the page says {rows[name]!r}, the chart {chart[name]!r}" for name in chart if name in rows and rows[name] != chart[name]]
    if bad:
        sys.exit("\n".join(f"   FAIL: {PAGE.name}: {line}" for line in bad))
    print(f"   {len(rows)} Helm values match the chart")


main()
