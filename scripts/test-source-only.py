#!/usr/bin/env python3
"""Exercise both release source policy views without examining real credentials."""
import os
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
import unittest


SCRIPT = Path(__file__).with_name("check-source-only.py").resolve()


class SourcePolicy(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name, "repo")
        self.root.mkdir()
        self.git("init", "-q")
        self.item = self.root / "item"
        self.item.write_text("#!/bin/sh\nexit 0\n")
        self.git("add", "item")
        self.tree = self.git("write-tree").strip()

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.root, text=True)

    def verify(self, *args, error=None):
        p = subprocess.run([sys.executable, str(SCRIPT), *args], cwd=self.root, text=True, capture_output=True, timeout=5)
        if error is None:
            self.assertEqual(p.returncode, 0, p.stderr)
        else:
            self.assertNotEqual(p.returncode, 0, p.stdout)
            self.assertIn(error, p.stderr)

    def test_exact_blob_not_worktree(self):
        self.item.write_bytes(b"\x7fELFsample")
        self.git("add", "item")
        binary_tree = self.git("write-tree").strip()
        self.item.write_text("plain")
        self.verify()
        self.verify("--tree", self.tree)
        self.verify("--tree", binary_tree, error="compiled release artifact: item")

    def test_worktree_not_exact_blob(self):
        self.item.write_bytes(b"\0asm\0\0\0\0")
        self.verify("--tree", self.tree)
        self.verify(error="compiled release artifact: item")

    def test_workflow_bytes_not_checkout(self):
        f = self.root / ".github/workflows/test.yml"
        f.parent.mkdir(parents=True)
        f.write_text("run: gh release upload v1 a\n")
        self.git("add", ".github")
        tree = self.git("write-tree").strip()
        f.unlink()
        self.verify("--tree", tree, error="release publication step requires review")
        self.verify("--tree", self.tree)

    def test_untracked_files_are_not_distributed(self):
        (self.root / "artifact").write_bytes(b"\x7fELF")
        self.verify()
        self.verify("--tree", self.tree)

    def test_pe_signature_split_across_reads(self):
        offset = 64 + 256 * 1024 - 2
        pe = bytearray(offset + 8)
        pe[:2] = b"MZ"
        struct.pack_into("<I", pe, 60, offset)
        pe[offset:offset+4] = b"PE\0\0"
        self.item.write_bytes(pe)
        self.git("add", "item")
        self.verify(error="compiled release artifact")
        self.verify("--tree", self.git("write-tree").strip(), error="compiled release artifact")

    def test_gitlink_rejected(self):
        commit = self.git("-c", "user.name=local", "-c", "user.email=local@localhost", "commit-tree", self.tree, "-m", "fixture").strip()
        self.git("update-index", "--add", "--cacheinfo", f"160000,{commit},dep")
        self.verify("--tree", self.git("write-tree").strip(), error="non-regular tracked entry: dep")

    @unittest.skipIf(os.name == "nt", "requires unprivileged symlink creation")
    def test_symlink_never_opened(self):
        self.item.unlink()
        self.item.symlink_to(self.root.parent / "does-not-exist")
        self.verify(error="non-regular tracked file: item")
        self.verify("--tree", self.tree)
        self.git("add", "item")
        self.verify("--tree", self.git("write-tree").strip(), error="non-regular tracked entry: item")

    @unittest.skipIf(os.name == "nt", "requires unprivileged symlink creation")
    def test_symlink_parent_never_followed(self):
        d = self.root / "folder"
        d.mkdir()
        (d / "a").write_text("ok")
        self.git("add", "folder")
        d.rename(self.root.parent / "outside")
        d.symlink_to(self.root.parent / "outside", target_is_directory=True)
        self.verify(error="non-directory tracked ancestor: folder/a")
        self.verify("--tree", self.git("write-tree").strip())

    def test_private_paths_rejected_without_opening_them(self):
        blob = self.git("rev-parse", self.tree + ":item").strip()
        names = [".env", ".env.production", "bot/state.session", "user/state.session-wal", "staging.local.env",
                 "accounts.yaml", "state.vault", "key.p12", ".ssh/config", "sessions/opaque", "private-media/clip"]
        for name in names:
            with self.subTest(name=name):
                self.git("read-tree", self.tree)
                self.git("update-index", "--add", "--cacheinfo", f"100644,{blob},{name}")
                self.verify(error="private runtime path is not a source artifact")
                self.verify("--tree", self.git("write-tree").strip(), error="private runtime path is not a source artifact")

    def test_templates_and_source_packages_allowed(self):
        for name in (".env.example", ".env.sample", "session/model.go", "secret/schema.go", "accounts.example.yaml"):
            p = self.root / name
            p.parent.mkdir(parents=True, exist_ok=True)
            p.write_text("public sample")
            self.git("add", "-f", name)
        self.verify()
        self.verify("--tree", self.git("write-tree").strip())

    def test_unknown_revision(self):
        self.verify("--tree", "revision-does-not-exist", error="source-only:")


if __name__ == "__main__":
    unittest.main()
