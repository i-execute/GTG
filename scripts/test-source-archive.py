#!/usr/bin/env python3
"""Exercise the release archive verifier against a tiny local Git repository."""
from pathlib import Path
import subprocess
import sys
import tempfile
import warnings
import zipfile


def run(*cmd, cwd):
    return subprocess.check_output(cmd, cwd=cwd, text=True)


script = str(Path(__file__).with_name("verify-source-archive.py").resolve())
with tempfile.TemporaryDirectory() as work:
    root = Path(work)
    run("git", "init", "-q", cwd=root)
    (root / "go.mod").write_text("module local.invalid/example\n")
    (root / "item_test.go").write_text("package item\n")
    (root / "testdata").mkdir()
    (root / "testdata" / "example").write_text("fixture\n")
    (root / "run").write_text("#!/bin/sh\nexit 0\n")
    (root / "run").chmod(0o755)
    sub = root / "component"
    (sub / "testdata").mkdir(parents=True)
    (sub / "example_test.go").write_text("package component\n")
    (sub / "testdata" / "sample").write_text("component sample\n")
    run("git", "add", ".", cwd=root)
    run("git", "update-index", "--chmod=+x", "run", cwd=root)
    tree = run("git", "write-tree", cwd=root).strip()
    run("git", "archive", "--format=zip", "--prefix=GTG/", "-o", "good.zip", tree, cwd=root)
    run(sys.executable, script, tree, "good.zip", cwd=root)
    run("git", "archive", "--format=zip", "--prefix=GTG/", "-o", "subtree.zip", tree + ":component", cwd=root)
    incomplete = subprocess.run([sys.executable, script, tree, "../subtree.zip"], cwd=sub, capture_output=True)
    if incomplete.returncode == 0:
        sys.exit("a component ZIP was accepted as the complete release tree from a subdirectory")
    run(sys.executable, script, tree, "../good.zip", cwd=sub)
    print("full release from a subdirectory accepted; component-only ZIP rejected")
    for problem in ("modified", "size", "mode", "missing", "extra", "duplicate", "unsafe", "directory", "dir-bytes", "duplicate-dir", "dir-kind", "dir-name"):
        with zipfile.ZipFile(root / "good.zip") as source, zipfile.ZipFile(root / "broken.zip", "w") as out:
            for entry in source.infolist():
                body = source.read(entry)
                if entry.filename == "GTG/testdata/":
                    if problem == "dir-bytes":
                        body = b"unexpected contents"
                    if problem == "duplicate-dir":
                        with warnings.catch_warnings():
                            warnings.simplefilter("ignore", UserWarning)
                            out.writestr(entry, body)
                            out.writestr(entry, body)
                        continue
                    if problem == "dir-kind":
                        entry.create_system = 3
                        entry.external_attr = 0o100644 << 16
                    if problem == "dir-name":
                        entry.filename += "/"
                if entry.filename == "GTG/item_test.go":
                    if problem == "missing":
                        continue
                    if problem == "modified":
                        body = b"x" * len(body)
                    if problem == "size":
                        body += b"x"
                    if problem == "mode":
                        entry.create_system = 3
                        entry.external_attr = 0o100755 << 16
                    if problem == "duplicate":
                        with warnings.catch_warnings():
                            warnings.simplefilter("ignore", UserWarning)
                            out.writestr(entry, body)
                            out.writestr(entry, body)
                        continue
                out.writestr(entry, body)
            for tag, name in (("extra","GTG/extra.file"), ("unsafe","GTG/../unsafe.file"), ("directory","GTG/not-in-tree/")):
                if problem == tag:
                    out.writestr(name, b"")
        result = subprocess.run([sys.executable, script, tree, "broken.zip"], cwd=root, capture_output=True)
        if result.returncode == 0:
            sys.exit(f"accepted invalid release ZIP: {problem}")
        print(f"{problem}: rejected")
    (root / "artifact").write_bytes(b"\x7fELF" + bytes(60))
    run("git", "add", "artifact", cwd=root)
    invalid_tree = run("git", "write-tree", cwd=root).strip()
    run("git", "archive", "--format=zip", "--prefix=GTG/", "-o", "compiled.zip", invalid_tree, cwd=root)
    result = subprocess.run([sys.executable, script, invalid_tree, "compiled.zip"], cwd=root, capture_output=True)
    if result.returncode == 0 or b"compiled release artifact: artifact" not in result.stderr:
        sys.exit("a byte-exact archive was not rejected by source policy")
    print("byte-exact archive containing a compiled artifact: rejected")
print("valid source archive accepted; twelve damaged archives and a non-source tree rejected")
