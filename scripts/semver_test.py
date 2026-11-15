#!/usr/bin/env python3
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

from semver import (
    LEVEL_MAJOR,
    LEVEL_MINOR,
    LEVEL_NONE,
    LEVEL_PATCH,
    CommitMsg,
    aggregate_level,
    bump_version,
    commit_level,
    parse_version,
)


class SemverTest(unittest.TestCase):
    def test_commit_levels(self) -> None:
        self.assertEqual(commit_level(CommitMsg("fix: arreglo", "")), LEVEL_PATCH)
        self.assertEqual(commit_level(CommitMsg("feat: nueva tool", "")), LEVEL_MINOR)
        self.assertEqual(commit_level(CommitMsg("feat!: romper api", "")), LEVEL_MAJOR)
        self.assertEqual(
            commit_level(CommitMsg("chore: deps", "BREAKING CHANGE: x")), LEVEL_MAJOR
        )
        self.assertEqual(commit_level(CommitMsg("docs: readme", "")), LEVEL_NONE)

    def test_aggregate(self) -> None:
        msgs = [
            CommitMsg("fix: a", ""),
            CommitMsg("feat: b", ""),
        ]
        self.assertEqual(aggregate_level(msgs), LEVEL_MINOR)

    def test_bump(self) -> None:
        self.assertEqual(bump_version((1, 2, 3), LEVEL_PATCH), (1, 2, 4))
        self.assertEqual(bump_version((1, 2, 3), LEVEL_MINOR), (1, 3, 0))
        self.assertEqual(bump_version((1, 2, 3), LEVEL_MAJOR), (2, 0, 0))

    def test_parse_version(self) -> None:
        self.assertEqual(parse_version("v1.0.0"), (1, 0, 0))
        self.assertEqual(parse_version(None), (0, 0, 0))


if __name__ == "__main__":
    unittest.main()
