#!/usr/bin/env python3
"""Generate the backlog contract models from contracts/yaml/*.schema.yaml.

go-jsonschema reads JSON Schema; the repo keeps the schemas in YAML. Convert each
one to a temporary JSON file, then generate one Go package into
internal/gen/backlog.
"""

import json
import subprocess
import tempfile
from pathlib import Path

import yaml

REPO = Path(__file__).resolve().parent.parent
SCHEMA_DIR = REPO / "contracts" / "yaml"
OUT = REPO / "internal" / "gen" / "backlog" / "models.gen.go"
SCHEMAS = ("item.schema.yaml", "project.schema.yaml")


def main() -> None:
    OUT.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as tmp:
        files = []
        for name in SCHEMAS:
            src = SCHEMA_DIR / name
            dst = Path(tmp) / f"{src.stem.removesuffix('.schema')}.json"
            dst.write_text(json.dumps(yaml.safe_load(src.read_text(encoding="utf-8"))), encoding="utf-8")
            files.append(str(dst))
        subprocess.run(
            [
                "go", "run", "github.com/atombender/go-jsonschema@latest",
                "-p", "backlogschema",
                "-o", str(OUT),
                "--only-models",
                "--disable-omitzero",
                "--capitalization", "ID",
                "--struct-name-from-title",
                "--tags", "yaml,json",
                *files,
            ],
            check=True,
            cwd=REPO,
        )
    print(f"wrote {OUT.relative_to(REPO)}")


if __name__ == "__main__":
    main()
