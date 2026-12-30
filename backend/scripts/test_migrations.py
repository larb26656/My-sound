import tempfile
import unittest
from datetime import datetime, timezone
from pathlib import Path

from migrations import create, find_problems

LEGACY = "000013_legacy.sql"
APPLIED = "20261230030000_applied.sql"


class CreateTest(unittest.TestCase):
    now = datetime(2026, 12, 30, 3, 0, 0, tzinfo=timezone.utc)

    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.directory = Path(tmp.name)

    def test_should_use_utc_timestamp_when_existing_migrations_are_older(self):
        (self.directory / LEGACY).touch()
        path = create(self.directory, "Add Example-Table", self.now)
        self.assertEqual(path.name, "20261230030000_add_example_table.sql")
        self.assertIn("-- +goose Up", path.read_text())
        self.assertIn("-- +goose Down", path.read_text())

    def test_should_advance_one_second_when_created_in_the_same_second(self):
        (self.directory / APPLIED).touch()
        path = create(self.directory, "second", self.now)
        self.assertEqual(path.name, "20261230030001_second.sql")

    def test_should_exit_when_name_is_empty(self):
        with self.assertRaises(SystemExit):
            create(self.directory, "", self.now)


class FindProblemsTest(unittest.TestCase):
    base = [LEGACY, APPLIED]

    def test_should_accept_when_no_migration_is_added(self):
        self.assertEqual(find_problems(self.base, self.base), [])

    def test_should_accept_when_new_migration_is_later(self):
        current = self.base + ["20261230030001_new.sql"]
        self.assertEqual(find_problems(self.base, current), [])

    def test_should_reject_when_new_migration_is_invalid(self):
        cases = {
            "sequential": ("000014_new.sql", "YYYYMMDDHHMMSS"),
            "impossible date": ("20261340030000_new.sql", "YYYYMMDDHHMMSS"),
            "older": ("20261230025959_new.sql", "must be later than"),
            "duplicate": ("20261230030000_new.sql", "also used by"),
        }
        for case, (name, expected) in cases.items():
            with self.subTest(case):
                problems = find_problems(self.base, self.base + [name])
                self.assertTrue(any(expected in p for p in problems), problems)

    def test_should_reject_when_base_migration_is_renamed(self):
        problems = find_problems(self.base, [LEGACY, "20261230040000_applied.sql"])
        self.assertTrue(any("must not be removed or renamed" in p for p in problems), problems)


if __name__ == "__main__":
    unittest.main()
