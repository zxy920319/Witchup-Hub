import unittest
from unittest.mock import patch

import yaml

import audit
from samples import VALID, ROOT, INVALID


class Baseline(unittest.TestCase):
    def test_p13(self):
        data = (audit.HERE.parent / "device-consent.md").read_bytes()
        self.assertEqual(audit.digest(data), audit.LOCK["p13_sha256"])

    def test_unreviewed_bytes(self):
        with self.assertRaisesRegex(ValueError, "OpenAPI digest"):
            audit.contract(b"openapi: 3.1.0\n")

    def test_route_drift_even_after_digest_update(self):
        api = dict(openapi="3.1.0", info={"version": audit.LOCK["version"]},
                   servers=[{"url": "/api/memory/v1"}], security=[{"HubBearer": []}], paths={})
        data = yaml.safe_dump(api).encode()
        with patch.dict(audit.LOCK, openapi_sha256=audit.digest(data)):
            with self.assertRaisesRegex(ValueError, "routes"):
                audit.contract(data)

    def test_fixture_coverage(self):
        records = [yaml.safe_load(text.split("\n---\n")[0])
                   for text in VALID.values() if text.startswith("---\n")]
        self.assertEqual({r["scope"] for r in records},
                         {"global", "space", "project", "repository", "component"})
        self.assertEqual({r["type"] for r in records},
                         {"project", "instruction", "spec", "decision", "knowledge", "reference", "note"})
        self.assertIn("change:github-4242-pr-17", VALID[ROOT + "CHANGELOG.md"])
        self.assertFalse(VALID[ROOT + "scratch/free.md"].startswith("---"))
        for case, overlay in INVALID.items():
            self.assertNotEqual(VALID | overlay, VALID, case)


if __name__ == "__main__":
    unittest.main()
