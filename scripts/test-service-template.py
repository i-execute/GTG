#!/usr/bin/env python3
"""Verify the optional system unit in a temporary systemd root without starting it."""
from pathlib import Path
import argparse
import configparser
import shutil
import subprocess
import tempfile


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--static-only", action="store_true", help="check the declared instance isolation settings without running systemd-analyze")
args = parser.parse_args()
source = Path(__file__).resolve().parents[1] / "examples/deploy/systemd/gtg-app@.service"
unit = configparser.ConfigParser(interpolation=None)
unit.optionxform = str
unit.read(source)
service = unit["Service"]
expected = {
    "User": "gtg-%i", "DynamicUser": "yes", "StateDirectory": "gtg-%i",
    "StateDirectoryMode": "0700", "UMask": "0077", "NoNewPrivileges": "yes",
    "ProtectHome": "yes", "PrivateTmp": "yes", "PrivateDevices": "yes", "LimitCORE": "0",
    "ProtectSystem": "strict", "WorkingDirectory": "/var/lib/gtg-%i",
    "CapabilityBoundingSet": "", "ExecStart": "/opt/gtg-app/%i/app",
}
for key, value in expected.items():
    if service.get(key) != value:
        raise SystemExit("unexpected service setting: "+key)
if args.static_only:
    print("Static unit settings verified; systemd-analyze was not run and no services were started.")
    raise SystemExit(0)
tool = shutil.which("systemd-analyze")
if not tool:
    raise SystemExit("install systemd-analyze to verify this optional Linux example")
with tempfile.TemporaryDirectory() as work:
    root = Path(work)
    units = root / "etc/systemd/system"
    units.mkdir(parents=True)
    shutil.copyfile(source, units / source.name)
    for name in ("basic", "multi-user", "network", "shutdown", "sysinit"):
        (units / (name+".target")).write_text("[Unit]\nDescription=Local fixture\nDefaultDependencies=no\n")
    for instance in ("alice", "bob"):
        binary = root / "opt/gtg-app" / instance / "app"
        binary.parent.mkdir(parents=True)
        args = [tool, "verify", "--man=no", "--generators=no", "--root", str(root), f"gtg-app@{instance}.service"]
        missing = subprocess.run(args, text=True, capture_output=True)
        if not missing.returncode or f"/opt/gtg-app/{instance}/app" not in missing.stderr:
            raise SystemExit(f"verifier did not require the {instance} executable: {missing.stderr}")
        binary.write_text("#!/bin/sh\nexit 0\n")
        binary.chmod(0o755)
        subprocess.run(args, check=True)
print("Two instance-specific paths verified in an isolated root; no services started")
