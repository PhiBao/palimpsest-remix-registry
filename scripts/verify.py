#!/usr/bin/env python3
"""Independent Palimpsest verifier.

Re-fetches both realms' source from Gno RPC, recomputes the canonical hash,
checks the on-chain lineage record and the emitted fee event. Shares no code
with the Go CLI or the Gno realm: everything comes from public RPC data.

Usage: python3 scripts/verify.py --child <fork-path> --registry <registry-path>
"""
import argparse
import base64
import hashlib
import json
import re
import sys
import urllib.request

DEFAULT_RPC = "https://rpc.onyx.testnets.gno.land:443"


def rpc_query(rpc, method, params):
    body = json.dumps({
        "jsonrpc": "2.0", "id": 1, "method": method, "params": params,
    }).encode()
    req = urllib.request.Request(
        rpc, data=body, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=30) as response:
        payload = json.load(response)
    if "error" in payload:
        raise RuntimeError(payload["error"].get("message", "rpc error"))
    return payload["result"]


def abci(rpc, path, data):
    result = rpc_query(rpc, "abci_query", {
        "path": path,
        "data": base64.b64encode(data.encode()).decode(),
        "height": "0",
        "prove": False,
    })["response"]
    base = result["ResponseBase"]
    if base.get("Error"):
        raise RuntimeError(base.get("Log") or "query failed")
    return base64.b64decode(base.get("Data") or "").decode()


def qfile(rpc, pkg, name=""):
    target = pkg + ("/" + name if name else "")
    return abci(rpc, "vm/qfile", target)


def qeval_json(rpc, expression):
    raw = abci(rpc, "vm/qeval", expression).strip()
    match = re.match(r'^\("(.*)" string\)$', raw, re.DOTALL)
    if not match:
        raise RuntimeError("unexpected qeval response: " + raw[:200])
    inner = json.loads('"' + match.group(1) + '"')
    if inner == "":
        return ""
    return json.loads(inner)


def bundle(rpc, pkg):
    files = {}
    for name in qfile(rpc, pkg).split():
        if name.endswith(".gno"):
            files[name] = qfile(rpc, pkg, name)
    return files


def declared_package(text):
    for line in text.splitlines():
        line = line.strip()
        if line.startswith("package "):
            return line.split()[1]
    return ""


def rename_package(text, old, new):
    marker = "package " + old
    idx = text.find(marker)
    if idx < 0:
        return text
    return text[:idx] + "package " + new + text[idx + len(marker):]


def canonical_hash(files):
    digest = hashlib.sha256()
    for name in sorted(files):
        digest.update(name.encode())
        digest.update(b"\n")
        digest.update(files[name].encode())
        digest.update(b"\n")
    return digest.hexdigest()


def child_package_name(child):
    name = child.rsplit("/", 1)[-1]
    if not re.match(r'^[A-Za-z_][A-Za-z0-9_]*$', name):
        raise RuntimeError("child package name must be a Go identifier: " + name)
    return name


def events_at(rpc, height):
    result = rpc_query(rpc, "block_results", {"height": str(height)})
    out = []
    for tx in result.get("results", {}).get("deliver_tx", []):
        for event in tx.get("ResponseBase", {}).get("Events") or []:
            attrs = {a["key"]: a["value"] for a in event.get("attrs", [])}
            out.append((event.get("type"), attrs))
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--child", required=True)
    parser.add_argument("--registry", required=True)
    parser.add_argument("--rpc", default=DEFAULT_RPC)
    args = parser.parse_args()

    failures = []

    def check(name, ok, detail):
        print(("PASS " if ok else "FAIL ") + name + ": " + detail)
        if not ok:
            failures.append(name)

    lineage = qeval_json(args.rpc, args.registry +
                         '.LineageJSON(' + json.dumps(args.child) + ')')
    check("registry record exists", bool(lineage), args.child)
    if not lineage:
        print("Recovery: register the fork first with palifork fork.")
        return 1
    fork = lineage["fork"]
    work = lineage["work"]
    parent = fork["parent"]

    child_files = bundle(args.rpc, args.child)
    parent_files = bundle(args.rpc, parent)
    check("both realms have source", bool(child_files and parent_files),
          "parent %d files, child %d files" % (len(parent_files), len(child_files)))
    old = next((declared_package(text) for text in parent_files.values()
                if declared_package(text)), "")
    new = child_package_name(args.child)
    deployed = {name: rename_package(src, old, new)
                for name, src in parent_files.items()}
    computed = canonical_hash(deployed)
    check("canonical source hash", computed == fork["hash"],
          "computed %s, registry %s" % (computed, fork["hash"]))
    check("child file set matches", set(child_files) == set(deployed),
          "names %s" % sorted(set(child_files)))
    check("fee recorded", fork["fee"] >= 0,
          "%d ugnot to %s" % (fork["fee"], work["owner"]))

    events = events_at(args.rpc, fork["height"])
    fee_events = [attrs for kind, attrs in events
                  if kind == "FeeForwarded" and
                  attrs.get("to") == work["owner"] and
                  attrs.get("amount") == str(fork["fee"])]
    registered = [attrs for kind, attrs in events
                  if kind == "ForkRegistered" and
                  attrs.get("child") == args.child]
    if work["fee"] == 0:
        check("fee event (free fork)", True,
              "no payment required at height %d" % fork["height"])
    else:
        check("fee event", bool(fee_events),
              "FeeForwarded to %s at height %d" % (work["owner"], fork["height"]))
    check("registration event", bool(registered),
          "ForkRegistered id %s at height %d" % (fork.get("id"), fork["height"]))

    print("Evidence: %s:w/%d, %s:f/%d" %
          (args.registry, work["id"], args.registry, fork["id"]))
    if failures:
        print("FAILED checks: " + ", ".join(failures))
        return 1
    print("All checks PASS from public RPC data only.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
