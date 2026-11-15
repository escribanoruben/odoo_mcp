#!/usr/bin/env python3
"""
Versión siguiente según Conventional Commits + SemVer (como semantic-release).

Reglas (commits desde el último tag):
  - BREAKING CHANGE o tipo con '!': major
  - feat: minor
  - fix, perf: patch
  - chore, docs, ci, etc.: no cuentan salvo BREAKING

Uso:
  semver.py              # bump automático
  semver.py patch        # fuerza patch|minor|major sobre el último tag
  semver.py --plan       # explica el bump sin imprimir solo el número
"""

from __future__ import annotations

import re
import subprocess
import sys
from dataclasses import dataclass
from typing import Iterable

# Nivel SemVer: 0 = sin release, 1 = patch, 2 = minor, 3 = major
LEVEL_NONE = 0
LEVEL_PATCH = 1
LEVEL_MINOR = 2
LEVEL_MAJOR = 3

LEVEL_NAMES = {LEVEL_NONE: "none", LEVEL_PATCH: "patch", LEVEL_MINOR: "minor", LEVEL_MAJOR: "major"}

HEADER_RE = re.compile(
    r"^(?P<type>[a-z]+)(?:\((?P<scope>[^)]+)\))?(?P<breaking>!)?:\s*(?P<subject>.+)$",
    re.IGNORECASE,
)

RELEASABLE_TYPES_PATCH = frozenset({"fix", "perf", "revert"})
RELEASABLE_TYPES_MINOR = frozenset({"feat"})


@dataclass
class CommitMsg:
    header: str
    body: str

    @property
    def full_text(self) -> str:
        return f"{self.header}\n{self.body}" if self.body else self.header


def run_git(*args: str) -> str:
    return subprocess.check_output(["git", *args], text=True).strip()


def last_tag() -> str | None:
    try:
        return run_git("describe", "--tags", "--abbrev=0", "--match", "v*")
    except subprocess.CalledProcessError:
        return None


def commits_since(tag: str | None) -> list[CommitMsg]:
    rev_range = f"{tag}..HEAD" if tag else "HEAD"
    raw = run_git("log", rev_range, "--format=%s%n%b%n--END--")
    if not raw:
        return []
    msgs: list[CommitMsg] = []
    for block in raw.split("--END--"):
        block = block.strip()
        if not block:
            continue
        lines = block.splitlines()
        header = lines[0]
        body = "\n".join(lines[1:]).strip()
        msgs.append(CommitMsg(header=header, body=body))
    return msgs


def is_merge_commit(header: str) -> bool:
    return header.startswith("Merge ") or header.startswith("release:")


def commit_level(msg: CommitMsg) -> int:
    if is_merge_commit(msg.header):
        return LEVEL_NONE
    text = msg.full_text
    if "BREAKING CHANGE" in text or "BREAKING-CHANGE" in text:
        return LEVEL_MAJOR

    m = HEADER_RE.match(msg.header)
    if not m:
        return LEVEL_NONE

    typ = m.group("type").lower()
    if m.group("breaking"):
        return LEVEL_MAJOR
    if typ in RELEASABLE_TYPES_MINOR:
        return LEVEL_MINOR
    if typ in RELEASABLE_TYPES_PATCH:
        return LEVEL_PATCH
    return LEVEL_NONE


def aggregate_level(commits: Iterable[CommitMsg]) -> int:
    level = LEVEL_NONE
    for msg in commits:
        level = max(level, commit_level(msg))
    return level


def parse_version(tag: str | None) -> tuple[int, int, int]:
    if not tag:
        return (0, 0, 0)
    tag = tag.lstrip("v")
    if "-" in tag:
        tag = tag.split("-", 1)[0]
    parts = tag.split(".")
    while len(parts) < 3:
        parts.append("0")
    return (int(parts[0]), int(parts[1]), int(parts[2]))


def bump_version(base: tuple[int, int, int], level: int) -> tuple[int, int, int]:
    major, minor, patch = base
    if level == LEVEL_MAJOR:
        return (major + 1, 0, 0)
    if level == LEVEL_MINOR:
        return (major, minor + 1, 0)
    if level == LEVEL_PATCH:
        return (major, minor, patch + 1)
    raise ValueError("no bump level")


def format_version(v: tuple[int, int, int]) -> str:
    return f"{v[0]}.{v[1]}.{v[2]}"


def forced_level(name: str) -> int:
    mapping = {"patch": LEVEL_PATCH, "minor": LEVEL_MINOR, "major": LEVEL_MAJOR}
    key = name.lower()
    if key not in mapping:
        raise SystemExit(f"bump inválido: {name} (usa patch, minor o major)")
    return mapping[key]


def main() -> None:
    args = [a for a in sys.argv[1:] if a]
    plan = False
    if args and args[0] == "--plan":
        plan = True
        args = args[1:]

    force: int | None = None
    if args:
        force = forced_level(args[0])

    tag = last_tag()
    base = parse_version(tag)
    msgs = commits_since(tag)
    auto = aggregate_level(msgs)
    level = force if force is not None else auto

    if level == LEVEL_NONE:
        print(
            "No hay commits que disparen release desde "
            f"{tag or '(inicio)'} (usa feat:/fix: o make release BUMP=patch).",
            file=sys.stderr,
        )
        raise SystemExit(1)

    next_v = format_version(bump_version(base, level))
    if plan:
        print(f"Último tag:     {tag or '(ninguno)'}")
        print(f"Base:           {format_version(base)}")
        print(f"Commits:        {len(msgs)}")
        print(f"Bump:           {LEVEL_NAMES[level]}" + (" (forzado)" if force else " (conventional)"))
        print(f"Próxima versión: {next_v}")
        return

    print(next_v)


if __name__ == "__main__":
    main()
