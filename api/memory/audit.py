"""Offline compatibility audit. Never execute upstream files or read the worktree."""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import subprocess

import yaml

HERE = Path(__file__).resolve().parent
LOCK = json.loads((HERE / "upstream.json").read_text())
ROUTES = {
    "/projects/{project_id}/spaces": ("get", "getProjectSpaces"),
    "/search": ("post", "searchMemory"),
    "/documents/{document_id}": ("get", "readDocument"),
    "/chunks/{chunk_id}": ("get", "readChunk"),
    "/context": ("post", "buildContext"),
}


def check(condition, label):
    if not condition:
        raise ValueError(f"Review required: {label}")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def contract(data):
    check(digest(data) == LOCK["openapi_sha256"], "OpenAPI digest")
    api = yaml.safe_load(data)
    check(api["openapi"] == "3.1.0" and api["info"]["version"] == LOCK["version"], "version")
    check(api["servers"] == [{"url": "/api/memory/v1"}], "API base")
    check(api["security"] == [{"HubBearer": []}], "authentication")
    check(api["paths"].keys() == ROUTES.keys(), "routes")
    for path, (method, op) in ROUTES.items():
        check(api["paths"][path][method]["operationId"] == op, path)


def audit(repo, ref):
    def git(*args):
        return subprocess.check_output(["git", "-C", repo, *args])

    sha = git("rev-parse", "--verify", "--end-of-options", ref + "^{commit}").decode().strip()

    def read(path):
        return git("cat-file", "blob", f"{sha}:{path}")

    contract(read("contracts/openapi.yaml"))
    for name, tree in LOCK["trees"].items():
        check(git("rev-parse", f"{sha}:{name}").decode().strip() == tree, name)
    check(sha == LOCK["commit"], "commit")
    projects = yaml.safe_load(read("registry/projects.yaml"))["projects"]
    by_slug = {p["slug"]: p for p in projects}
    check(len(by_slug) == 6 and by_slug["witchup-home"]["spaces"] == [], "projects")
    check(sum(p["spaces"] == ["witchup"] for p in projects) == 5, "membership")
    ids, counts = set(), Counter()
    for entry in git("ls-tree", "-rz", sha, "data").split(b"\0"):
        if not entry.startswith(b"100644 blob "):
            continue
        path = entry.split(b"\t", 1)[1].decode()
        if not path.endswith(".md") or path.endswith("/index.md"):
            continue
        header, separator, _ = read(path).decode().partition("\n---\n")
        check(header.startswith("---\n") and separator, path)
        meta = yaml.safe_load(header)
        check(meta["id"] not in ids, "duplicate document")
        ids.add(meta["id"])
        _, area, slug, *_ = path.split("/")
        scope = {"projects": "project", "spaces": "space", "global": "global"}[area]
        check(meta["scope"] == scope, path)
        if scope == "project":
            check(meta["project_id"] == by_slug[slug]["project_id"], path)
        if scope == "space":
            check(meta["space_id"] == slug == "witchup", path)
        counts[scope, meta["type"]] += 1
    check(counts == {("global", "spec"): 1, ("space", "reference"): 14,
                     ("space", "spec"): 1, ("project", "project"): 6,
                     ("project", "reference"): 5}, "baseline inventory")
    print(sha, LOCK["version"], len(ids), "documents")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("repo")
    parser.add_argument("--ref", default="HEAD")
    args = parser.parse_args()
    check(digest((HERE.parent / "device-consent.md").read_bytes()) == LOCK["p13_sha256"], "P13")
    audit(args.repo, args.ref)
