"""Validate synthetic TestOwnerSessions -v MI_RESPONSE payloads on stdin.

Pass the pinned Memory contracts/openapi.yaml path. Requires PyYAML and
jsonschema. RET-02 semantic matching and IDX-04 remain deferred to MI-F01.
"""
import json
import sys
from pathlib import Path

import yaml
from jsonschema import Draft202012Validator, FormatChecker

spec = yaml.safe_load(Path(sys.argv[1]).read_text(encoding="utf-8"))
routes = {path.split("/")[1]: (item.get("get") or item["post"])["responses"]
          for path, item in spec["paths"].items()}
seen = set()
for line in sys.stdin:
    route, status, data = line.split(maxsplit=2)
    response = routes[route][status]
    if "$ref" in response:
        response = spec["components"]["responses"][response["$ref"].split("/")[-1]]
    schema = response["content"]["application/json"]["schema"]
    validator = Draft202012Validator(dict(schema, components=spec["components"]),
                                      format_checker=FormatChecker())
    validator.validate(json.loads(data))
    seen.add((route, status))

if {route for route, status in seen if status == "200"} != set(routes):
    raise SystemExit("missing successful operation")
if not {"400", "401", "404", "409", "422", "503"} <= {s for _, s in seen}:
    raise SystemExit("missing error response")
print("Validated", len(seen), "operation/status pairs against", spec["info"]["version"])
