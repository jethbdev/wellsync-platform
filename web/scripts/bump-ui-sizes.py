#!/usr/bin/env python3
"""
One-step bump for common Tailwind size utilities under lib/components/ui.
Run from repo root: python web/scripts/bump-ui-sizes.py
"""
from __future__ import annotations

import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1] / "src/lib/components/ui"

# Next step on default Tailwind spacing scale (integers + 3.5)
NEXT: dict[str, str] = {
    "3": "3.5",
    "3.5": "4",
    "4": "5",
    "5": "6",
    "6": "7",
    "7": "8",
    "8": "9",
    "9": "10",
    "10": "11",
    "11": "12",
    "12": "14",
    "14": "16",
    "16": "20",
    "20": "24",
    "24": "28",
    "28": "32",
    "32": "36",
    "36": "40",
    "40": "44",
    "44": "48",
    "48": "52",
    "52": "56",
    "56": "60",
    "60": "64",
    "64": "72",
    "72": "80",
    "80": "96",
}

SIZE_PREFIXES = (
    "h-",
    "min-h-",
    "max-h-",
    "w-",
    "min-w-",
    "max-w-",
    "size-",
)


def bump_prefixed_number(content: str, prefix: str) -> str:
    """Replace prefix<number> where number maps through NEXT. Preserves trailing !."""

    esc = re.escape(prefix)

    def repl(m: re.Match[str]) -> str:
        n = m.group(1)
        bang = m.group(2) or ""
        if n not in NEXT:
            return m.group(0)
        return f"{prefix}{NEXT[n]}{bang}"

    return re.sub(rf"{esc}(\d+(?:\.\d+)?)(!)?(?=\s|[\"'\`\]]|$)", repl, content)


def bump_gap_padding(content: str) -> str:
    """Bump gap-*, p-*, px-*, py-*, ps-*, pe-*, pt-*, pb-*, pl-*, pr-* one spacing step."""

    small_next = {"0.5": "1", "1": "1.5", "1.5": "2", "2": "2.5", "2.5": "3", "3": "3.5", "3.5": "4"}

    def next_space(n: str) -> str | None:
        if n in small_next:
            return small_next[n]
        if n in NEXT:
            return NEXT[n]
        return None

    prefixes = (
        "gap-",
        "p-",
        "px-",
        "py-",
        "ps-",
        "pe-",
        "pt-",
        "pb-",
        "pl-",
        "pr-",
    )
    out = content
    # Delimiter so `p-2` does not match inside `...pr-8` or `...from-top-2`.
    delim = r'(?:^|[\s"\':;\[\]`])'
    for pref in prefixes:
        esc = re.escape(pref)

        def repl_factory(pfx: str):
            def repl(m: re.Match[str]) -> str:
                delim_part = m.group(1)
                n = m.group(2)
                bang = m.group(3) or ""
                nx = next_space(n)
                if nx is not None:
                    return delim_part + f"{pfx}{nx}{bang}"
                return m.group(0)

            return repl

        out = re.sub(
            rf"({delim})({esc})(\d+(?:\.\d+)?)(!)?(?=\s|[\"'\`\]]|$)",
            repl_factory(pref),
            out,
        )
    return out


def bump_text_steps(content: str) -> str:
    """Slightly larger copy: standalone text-xs -> text-sm (skip opacity modifiers)."""

    return re.sub(r"\btext-xs(?!/)", "text-sm", content)


def bump_text_sm(content: str) -> str:
    """Body / control copy: text-sm -> text-base (skip opacity modifiers text-sm/…)."""

    return re.sub(r"\btext-sm\b(?!/)", "text-base", content)


def process_file(path: Path) -> tuple[bool, str]:
    raw = path.read_text(encoding="utf-8")
    out = raw
    for prefix in SIZE_PREFIXES:
        out = bump_prefixed_number(out, prefix)
    out = bump_gap_padding(out)
    out = bump_text_steps(out)
    out = bump_text_sm(out)
    if out != raw:
        path.write_text(out, encoding="utf-8")
        return True, path.relative_to(path.parents[3]).as_posix()
    return False, ""


def main() -> None:
    changed: list[str] = []
    for path in sorted(ROOT.rglob("*.svelte")):
        did, rel = process_file(path)
        if did:
            changed.append(rel)
    for path in sorted(ROOT.rglob("*.ts")):
        did, rel = process_file(path)
        if did:
            changed.append(rel)
    print(f"Updated {len(changed)} files")
    for c in changed[:40]:
        print(" ", c)
    if len(changed) > 40:
        print(f"  ... and {len(changed) - 40} more")


if __name__ == "__main__":
    main()
