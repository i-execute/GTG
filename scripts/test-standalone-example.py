#!/usr/bin/env python3
"""Build once, then inspect post-build schema additions in a source-free directory."""
import argparse
from contextlib import ExitStack
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import uuid
import zlib


def check(ok, message):
    if not ok:
        raise RuntimeError(message)


def exercise(command, directory, env, requests):
    data = "".join(json.dumps(item, separators=(",", ":")) + "\n" for item in requests)
    p = subprocess.run(command, cwd=directory, env=env, input=data, text=True, capture_output=True, timeout=30)
    check(p.returncode == 0, f"example exited {p.returncode}: {p.stderr}")
    rows = [json.loads(i) for i in p.stdout.splitlines()]
    check(len(rows) == len(requests), "incomplete JSON-lines response")
    return rows


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, help="copy the verified host executable to a new file")
    parser.add_argument("--linux-386", action="store_true", help="on compatible Linux x86 hosts, compile and execute the 32-bit x86 example")
    parser.add_argument("--qemu-i386", type=Path, help="run the Linux/386 example under an explicitly supplied QEMU user-mode emulator, not native hardware")
    args = parser.parse_args()
    runner = None
    if args.qemu_i386 is not None:
        if not args.linux_386:
            parser.error("--qemu-i386 requires --linux-386")
        runner = args.qemu_i386.resolve(strict=True)
        if not runner.is_file() or not os.access(runner, os.X_OK):
            parser.error("--qemu-i386 must be an executable file")
    tip = Path(__file__).resolve().parents[1]
    build_env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local", GOMAXPROCS="1", CGO_ENABLED="0")
    for key in ("GOOS","GOARCH","GOFLAGS"):
        build_env.pop(key,None)
    if args.linux_386:
        host = subprocess.check_output(["go","env","GOHOSTOS","GOHOSTARCH"], env=build_env,text=True).split()
        check(host[0]=="linux" and (runner is not None or host[1] in {"386","amd64"}),"--linux-386 requires a Linux host with native execution or --qemu-i386")
        build_env.update(GOOS="linux",GOARCH="386")
    target = subprocess.check_output(["go","env","GOOS","GOARCH"], env=build_env,text=True).split()
    if args.output and args.output.exists():
        raise ValueError(f"output already exists: {args.output}")
    with tempfile.TemporaryDirectory() as work, ExitStack() as cleanup:
        tmp = Path(work)
        isolated = tmp / "deploy"
        isolated.mkdir()
        if hasattr(os,"geteuid"):
            uid=os.geteuid()
            print(f"test process effective UID={uid} ({'non-root' if uid else 'root; repeat as the intended service user'})")
        name = "schema-inspect.exe" if target[0] == "windows" else "schema-inspect"
        binary = isolated / name
        subprocess.run(["go","build","-p","1","-mod=readonly","-trimpath","-buildvcs=false","-o",str(binary),"./examples/schema-inspect"], cwd=tip, env=build_env, check=True)
        digest = hashlib.sha256(binary.read_bytes()).hexdigest()
        build_info = subprocess.check_output(["go","version","-m",str(binary)], env=build_env,text=True)
        check("CGO_ENABLED=0" in build_info, "expected pure-Go build")
        if target[0]=="linux" and (readelf:=shutil.which("readelf")):
            headers = subprocess.check_output([readelf,"-l","-d",str(binary)],text=True)
            check("INTERP" not in headers and "(NEEDED)" not in headers,"unexpected dynamic loader/library entry")
            print("ELF: no dynamic loader or shared-library dependencies")
        home = tmp / "empty-home"
        home.mkdir(mode=0o700)
        env={"PATH":str(tmp/"no-toolchain"),"HOME":str(home),"USERPROFILE":str(home),"TZ":"UTC","GTG_SCHEMA_REFRESH_DISABLE":"1"}
        if os.name=="nt":
            env["SystemRoot"]=os.environ["SystemRoot"]
        if os.name == "posix" and os.geteuid() != 0:
            cleanup.callback(isolated.chmod, isolated.stat().st_mode & 0o777)
            cleanup.callback(binary.chmod, binary.stat().st_mode & 0o777)
            binary.chmod(0o555)
            isolated.chmod(0o555)
            try:
                (isolated / "unexpected-write").touch(exist_ok=False)
            except PermissionError:
                pass
            else:
                raise RuntimeError("deployment directory is unexpectedly writable by the test user")
            if os.access(binary, os.W_OK):
                raise RuntimeError("deployment binary is unexpectedly writable by the test user")
            print("deployment: executable and directory are read-only to the non-root test process")
        cmd=[str(binary)] if runner is None else [str(runner), str(binary)]
        if runner is not None:
            print("execution: Linux/386 through the supplied user-mode emulator; not a native hardware test")
        initial=exercise(cmd,isolated,env,[{"op":"status"}])[0]
        base=initial["layer"]
        check(base>0 and initial["tl_declarations"]>1000 and initial["bot_methods"]>100,"incomplete embedded catalogs")
        requests=[]; expected=[]; old=None
        for offset in (1,2):
            token=uuid.uuid4().hex; ctor="value"+token; method="demo.read"+token; bot="getItem"+token
            check(token.encode() not in binary.read_bytes(),"future name found in binary before input")
            c=ctor+" = Demo"; m=method+" = Demo"; crc=lambda x: f"{zlib.crc32(x.encode()):08x}"
            tl=c.replace(" =", "#"+crc(c)+" =")+";\n---functions---\n"+m.replace(" =", "#"+crc(m)+" =")+";\n"
            spec={"source_url":"https://core.telegram.org/bots/api","sha256":"a"*64,"revision":"fixture-"+str(offset),"types":[{"name":"Item","fields":[]}],"methods":[{"name":bot,"parameters":[]}]}
            requests.extend([{"op":"find-tl","name":method},{"op":"find-bot","name":bot},{"op":"load-tl","layer":base+offset,"tl":tl},{"op":"load-bot","catalog":spec},{"op":"find-tl","name":method},{"op":"find-bot","name":bot}])
            expected.extend([{"found":False},{"found":False},{"layer":base+offset,"tl_declarations":2},{"bot_methods":1},{"found":True,"id":crc(m),"name":method,"function":True},{"found":True,"name":bot}])
            if old:
                requests.extend([{"op":"find-tl","name":old[0]},{"op":"find-bot","name":old[1]}])
                expected.extend([{"found":False},{"found":False}])
            old=(method,bot)
        requests.extend([{"op":"load-tl","layer":base,"tl":tl},{"op":"load-bot","catalog":{}},{"op":"find-tl","name":old[0]},{"op":"find-bot","name":old[1]}])
        expected.extend([{"error":None},{"error":None},{"found":True,"name":old[0]},{"found":True,"name":old[1]}])
        actual=exercise(cmd,isolated,env,requests)
        for i,(wanted,row) in enumerate(zip(expected,actual)):
            check(all(k in row and (row[k]==v if v is not None else bool(row[k])) for k,v in wanted.items()),f"unexpected operation {i}: {row}")
        check(sorted(x.name for x in isolated.iterdir())==[name],"deployment directory acquired extra files")
        check(hashlib.sha256(binary.read_bytes()).hexdigest()==digest,"binary changed")
        print(f"target={'/'.join(target)} sha256={digest} bytes={binary.stat().st_size} bundled_layer={base}")
        print(f"fresh process: {len(actual)} operations, two post-build TL/Bot API updates, rollback preserved, deployment directory contains one executable")
        if args.output:
            args.output.parent.mkdir(parents=True,exist_ok=True)
            with args.output.open("xb") as dst,binary.open("rb") as src:
                shutil.copyfileobj(src,dst)
            args.output.chmod(0o755)
            print(f"saved {args.output}")


if __name__=="__main__":
    try:
        main()
    except (OSError,ValueError,RuntimeError,subprocess.SubprocessError) as e:
        sys.exit(f"standalone smoke: {e}")
