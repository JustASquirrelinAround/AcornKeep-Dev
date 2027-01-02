"""Run the Linux CLI only inside disposable, offline containers with fictional jobs."""

import json
import os
import shutil
import subprocess
import tempfile
from pathlib import Path

images = ["debian:bookworm-slim", "quay.io/fedora/fedora-minimal:43"]
binary = Path(os.getenv("SCANNER", "./acornkeep")).resolve()
emulator = os.getenv("ARM_EMULATOR")
sources = {
    "/etc/systemd/system/photos.timer": "[Timer]\nOnCalendar=daily\n",
    "/etc/systemd/system/photos.service": "[Service]\nExecStart=/opt/photos.sh\nExecStartPre=/usr/bin/true\n",
    "/opt/photos.sh": "#!/bin/sh\ntouch /out/ran\n",
    "/etc/cron.d/check": "@daily root /usr/local/bin/check.sh\n",
    "/usr/local/bin/check.sh": "#!/bin/sh\ntouch /out/ran\n",
    "/usr/local/bin/private.sh": "#!/bin/sh\necho private\n",
    "/usr/local/bin/blob": "abc\0xyz",
}
check = """
set -eu
cd /out
export ACORNKEEP_DATA=/out/db
"$@" scan --output report.json >&2
test "$(stat -c %a report.json)" = 600
test ! -e db
test ! -e ran
if "$@" scan --output report.json >/dev/null 2>&1; then exit 1; fi
cat report.json
"""
with tempfile.TemporaryDirectory() as folder:
    root = Path(folder)
    args = [
        "docker",
        "run",
        "--rm",
        "--network",
        "none",
        "--read-only",
        "--tmpfs",
        "/out:mode=1777",
        "--hostname",
        "lab-01",
    ]
    for path, text in sources.items():
        f = root / path[1:]
        f.parent.mkdir(parents=True, exist_ok=True)
        f.write_bytes(text.encode())
        f.chmod(0o700 if "private" in path else 0o755)
    (root / "usr/local/bin/link").symlink_to("/opt/photos.sh")
    shutil.copyfile(binary, root / "acornkeep")
    (root / "acornkeep").chmod(0o755)
    for path in [
        "/acornkeep",
        "/etc/systemd/system",
        "/usr/local/bin",
        "/opt",
        "/etc/cron.d",
    ]:
        src = root / path[1:]
        src.chmod(0o755)
        args.extend(["-v", f"{src}:{path}:ro"])
    command = ["/acornkeep"]
    if emulator:
        shutil.copyfile(emulator, root / "qemu")
        (root / "qemu").chmod(0o755)
        args.extend(["-v", f"{root}/qemu:/qemu:ro"])
        command.insert(0, "/qemu")
    for image in images:
        for uid in ["0", "10001"]:
            print(image, uid, flush=True)
            data = subprocess.check_output(
                [
                    *args,
                    "--user",
                    uid,
                    image,
                    "/bin/sh",
                    "-c",
                    check,
                    "fixture",
                    *command,
                ],
                timeout=180,
            )
            report = json.loads(data)
            assert report["machine"]["hostname"] == "lab-01"
            captured = {x["path"]: x for x in report["files"]}
            skipped = {x["path"]: x for x in report["issues"]}
            assert skipped.get("/usr/bin/true", {}).get("reason") == "packaged", (
                list(captured),
                skipped,
            )
            assert skipped["/usr/local/bin/link"]["reason"] == "link"
            assert skipped["/usr/local/bin/blob"]["reason"] == "binary"
            for path, text in sources.items():
                if "blob" in path:
                    continue
                if "private" in path and uid != "0":
                    assert skipped[path]["reason"] == "unreadable"
                    continue
                assert captured[path]["contents"] == text
                assert captured[path]["package"] == "unowned", (
                    path,
                    captured[path]["package"],
                )
            paths = {f["id"]: f["path"] for f in report["files"]}
            groups = [[paths[id] for id in g["files"]] for g in report["suggestions"]]
            assert [
                "/etc/systemd/system/photos.timer",
                "/etc/systemd/system/photos.service",
                "/opt/photos.sh",
            ] in groups
            assert ["/etc/cron.d/check", "/usr/local/bin/check.sh"] in groups
            assert sorted(path for group in groups for path in group) == sorted(
                paths.values()
            )
            if os.getenv("SCAN_REPORTS"):
                (
                    Path(os.environ["SCAN_REPORTS"])
                    / (image.split(":")[0].split("/")[-1] + uid + ".json")
                ).write_bytes(data)
print("Offline scan checks passed")
