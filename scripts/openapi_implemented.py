#!/usr/bin/env python3
"""Print the implemented part of an OpenAPI contract.

Usage: openapi_implemented.py --tags-from FILE [--tags-from FILE ...] CONTRACT

The contract lists the tags of the operations a server implements in its
root field `x-implemented-tags` (api/CONTRACTS.md). Only those operations are
bound by the compatibility rules; the rest are drafts. This prints CONTRACT
with every other operation removed, so that `make contract-breaking` compares
what the rules cover.

The tags are the union of the lists in the --tags-from files. Passing both
the base and the changed contract keeps an operation under the check even if
a change takes its tag off the list.
"""
import json
import sys

METHODS = {"get", "put", "post", "delete", "options", "head", "patch", "trace"}


def load(path):
    with open(path, encoding="utf-8") as f:
        return json.load(f)  # the contract is written in JSON syntax


def main(argv):
    sources, contract = [], None
    args = iter(argv)
    for arg in args:
        if arg == "--tags-from":
            sources.append(next(args, None))
        elif contract is None:
            contract = arg
        else:
            contract = None
            break
    if contract is None or not sources or None in sources:
        sys.stderr.write(__doc__)
        return 2

    tags = set()
    for source in sources:
        listed = load(source).get("x-implemented-tags", [])
        if not isinstance(listed, list) or not all(isinstance(t, str) for t in listed):
            sys.stderr.write(f"{source}: x-implemented-tags must be a list of strings\n")
            return 2
        tags.update(listed)
    if not tags:
        sys.stderr.write("no x-implemented-tags in any --tags-from file\n")
        return 2

    doc = load(contract)
    kept = {}
    for path, item in doc.get("paths", {}).items():
        operations = {
            key: value
            for key, value in item.items()
            if key not in METHODS or tags.intersection(value.get("tags", []))
        }
        if any(key in METHODS for key in operations):
            kept[path] = operations
    if not kept:
        # An empty comparison would pass whatever changed.
        sys.stderr.write(f"{contract}: no operation carries an implemented tag\n")
        return 2
    doc["paths"] = kept
    json.dump(doc, sys.stdout, ensure_ascii=False, indent=2)
    sys.stdout.write("\n")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
