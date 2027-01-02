#!/usr/bin/env python3
"""Compare a release source ZIP with the exact Git tree it claims to ship."""
import argparse
import hashlib
from pathlib import Path, PurePosixPath
import stat
import subprocess
import sys
import zipfile


def verify(revision, archive):
    tree = subprocess.check_output(["git", "rev-parse", "--verify", "--end-of-options", revision + "^{tree}"], text=True).strip()
    fmt = subprocess.check_output(["git", "rev-parse", "--show-object-format"], text=True).strip()
    entries = subprocess.check_output(["git", "ls-tree", "--full-tree", "-r", "-l", "-z", tree]).split(b"\0")
    expected = {}
    for entry in filter(None, entries):
        metadata, rawpath = entry.split(b"\t", 1)
        mode, kind, oid, size = metadata.decode("ascii").split()
        if kind != "blob" or mode not in {"100644", "100755"}:
            raise ValueError(f"unsupported source entry {rawpath!r} ({mode} {kind})")
        expected[rawpath.decode("utf-8")] = (int(mode, 8), oid, int(size))
    policy = Path(__file__).with_name("check-source-only.py")
    subprocess.run([sys.executable, str(policy), "--tree", tree], check=True)
    seen = set()
    directories = set()
    with zipfile.ZipFile(archive) as source:
        for record in source.infolist():
            name = record.filename
            parts = name.rstrip("/").split("/")
            if parts[0] != "GTG" or not all(p and p not in {".", "..", ".git"} for p in parts) or "\\" in name:
                raise ValueError(f"unexpected archive path: {name}")
            key = "/".join(parts[1:])
            if record.is_dir():
                unix_type = stat.S_IFMT(record.external_attr >> 16) if record.create_system == 3 else 0
                if name != "/".join(parts) + "/" or name in directories or record.file_size or unix_type not in (0, stat.S_IFDIR):
                    raise ValueError(f"duplicate or invalid directory entry: {name}")
                directories.add(name)
                if key and not any(p.startswith(key + "/") for p in expected):
                    raise ValueError(f"unexpected directory: {name}")
                continue
            if key not in expected or key in seen:
                raise ValueError(f"extra or duplicate file: {name}")
            mode, oid, size = expected[key]
            if record.file_size != size:
                raise ValueError(f"size mismatch: {name}")
            digest = hashlib.new(fmt, b"blob " + str(size).encode("ascii") + b"\0")
            with source.open(record) as payload:
                for chunk in iter(lambda: payload.read(256 * 1024), b""):
                    digest.update(chunk)
            actual_mode = record.external_attr >> 16
            if record.create_system == 0 and record.external_attr == 0:
                actual_mode = 0o100644
            if digest.hexdigest() != oid or actual_mode != mode:
                raise ValueError(f"content or mode mismatch: {name}")
            seen.add(key)
    if missing := sorted(expected.keys() - seen):
        raise ValueError("missing source files: " + ", ".join(missing[:8]))
    tests = sum(k.endswith("_test.go") for k in seen)
    fixtures = sum("testdata" in PurePosixPath(k).parts[:-1] for k in seen)
    if not tests or not fixtures:
        raise ValueError("release does not include Go tests and fixtures")
    print(f"{tree}: {len(seen)} tracked source files, {tests} Go test files, {fixtures} testdata files; paths, modes and contents match")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("revision")
    parser.add_argument("archive")
    args = parser.parse_args()
    try:
        verify(args.revision, args.archive)
    except (OSError, ValueError, RuntimeError, subprocess.CalledProcessError, zipfile.BadZipFile) as error:
        sys.exit(f"verify-source-archive: {error}")
