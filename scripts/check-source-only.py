#!/usr/bin/env python3
"""Check tracked worktree files, or the immutable blobs of a specified Git tree."""
import argparse
import os
from pathlib import Path, PurePosixPath
import re
import stat
import struct
import subprocess
import sys


MAGICS = {
    b"\x7fELF", b"\0asm", bytes.fromhex("feedface"), bytes.fromhex("feedfacf"),
    bytes.fromhex("cefaedfe"), bytes.fromhex("cffaedfe"), bytes.fromhex("cafebabe"),
    bytes.fromhex("cafebabf"), bytes.fromhex("bebafeca"), bytes.fromhex("bfbafeca"),
}
PUBLISHING = re.compile(
    rb"\bgh\s+release\s+(?:create|upload)\b|(?:softprops/action-gh-release|ncipollo/release-action|"
    rb"actions/upload-release-asset|goreleaser/goreleaser-action)@|https?://uploads\.github\.com/repos/", re.I,
)


def inspect(path, stream, size):
    head = stream.read(min(size, 64))
    if len(head) != min(size, 64):
        raise ValueError(f"incomplete object: {path}")
    if head[:4] in MAGICS or head.startswith(b"!<arch>\n"):
        raise ValueError(f"compiled release artifact: {path}")
    pe = struct.unpack_from("<I", head, 60)[0] if head.startswith(b"MZ") and len(head) == 64 else 0
    signature = bytearray()
    workflow = bytearray() if path.parts[:2] == (".github", "workflows") and path.suffix.lower() in {".yml", ".yaml"} else None
    data = head
    pos = 0
    while data:
        if workflow is not None:
            workflow.extend(data)
        if pe:
            start, end = max(pos, pe), min(pos + len(data), pe + 4)
            if start < end:
                signature.extend(data[start-pos:end-pos])
        pos += len(data)
        data = stream.read(min(size - pos, 256 * 1024)) if pos < size else b""
    if pos != size:
        raise ValueError(f"incomplete object: {path}")
    if signature == b"PE\0\0":
        raise ValueError(f"compiled release artifact: {path}")
    if workflow is not None and PUBLISHING.search(workflow):
        raise ValueError(f"release publication step requires review: {path}")


def private_runtime_path(path):
    name = path.name.lower()
    dirs = {part.lower() for part in path.parts[:-1]}
    if dirs & {".ssh", ".gtg", ".codex", "secrets", "sessions", "private-media", "conversations"}:
        return True
    if name in {".env", "session.json", "vault.bin", "auth.json", "accounts.yaml", "accounts.yml",
                "id_ed25519", "id_rsa"}:
        return True
    if name.startswith(".env.") and name not in {".env.example", ".env.sample"}:
        return True
    return name.endswith((".session", ".session-journal", ".session-wal", ".session-shm", ".vault",
                          "-vault.bin", ".local.env", ".token", ".secret", ".key", ".pem", ".p12", ".pfx"))


def entries(data):
    for entry in filter(None, data.split(b"\0")):
        metadata, rawpath = entry.split(b"\t", 1)
        mode, a, b = metadata.split()
        path = PurePosixPath(os.fsdecode(rawpath))
        if private_runtime_path(path):
            raise ValueError(f"private runtime path is not a source artifact: {path}")
        if mode not in {b"100644", b"100755"}:
            raise ValueError(f"non-regular tracked entry: {path}")
        yield path, a, b


def check_tree(revision):
    tree = subprocess.check_output(["git", "rev-parse", "--verify", "--end-of-options", revision+"^{tree}"], text=True).strip()
    listing = subprocess.check_output(["git", "ls-tree", "-r", "-z", "--full-tree", tree])
    with subprocess.Popen(["git", "cat-file", "--batch"], stdin=subprocess.PIPE, stdout=subprocess.PIPE) as blobs:
        count = 0
        try:
            for path, kind, oid in entries(listing):
                if kind != b"blob":
                    raise ValueError(f"unexpected Git object: {path}")
                blobs.stdin.write(oid+b"\n")
                blobs.stdin.flush()
                header = blobs.stdout.readline().split()
                if len(header) != 3 or header[:2] != [oid, b"blob"]:
                    raise ValueError(f"unreadable Git blob: {path}")
                size = int(header[2])
                inspect(path, blobs.stdout, size)
                if blobs.stdout.read(1) != b"\n":
                    raise ValueError(f"incomplete Git blob: {path}")
                count += 1
        finally:
            blobs.stdin.close()
        if blobs.wait():
            raise ValueError("git cat-file failed")
    return tree, count


def check_worktree():
    root = Path(subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip())
    listing = subprocess.check_output(["git", "-C", str(root), "ls-files", "--stage", "-z"])
    count = 0
    for rel, _, stage in entries(listing):
        if stage != b"0":
            raise ValueError(f"unmerged tracked entry: {rel}")
        file = root
        for part in rel.parts[:-1]:
            file = file / part
            if not stat.S_ISDIR(file.lstat().st_mode):
                raise ValueError(f"non-directory tracked ancestor: {rel}")
        file = file / rel.name
        if not stat.S_ISREG(file.lstat().st_mode):
            raise ValueError(f"non-regular tracked file: {rel}")
        with file.open("rb") as src:
            inspect(rel, src, os.fstat(src.fileno()).st_size)
        count += 1
    return "worktree", count


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tree", metavar="REVISION", help="inspect immutable Git blobs, not checkout contents")
    args = parser.parse_args()
    try:
        label, count = check_tree(args.tree) if args.tree is not None else check_worktree()
        print(f"source-only: {label}: {count} regular tracked files; no compiled artifacts or recognized release-publishing steps")
    except (OSError, ValueError, subprocess.SubprocessError) as error:
        sys.exit(f"source-only: {error}")
