# AcornKeep | @TARGET@
# Run locally. Only files you select can be included.
import datetime
import json
import os
from pathlib import Path
import plistlib
import re
import shlex
import shutil
import stat
import subprocess
import sys

platform = "@OS@"
sources = @SOURCES@
machine = "@NAME@"
package_tool = "@PACKAGE@"
if sys.platform != ("darwin" if platform == "macOS" else "linux"):
    sys.exit("Choose the correct operating system in AcornKeep.")

terminal = os.fdopen(3)
if not terminal.isatty():
    sys.exit("Open the script in an interactive terminal.")


def ask(message):
    print(message, end=" ", flush=True)
    return terminal.readline().strip()


# File checks
def text(path):
    if path.resolve(strict=True) != path or not path.is_file():
        raise ValueError("Not a regular local file")
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as stream:
        if not stat.S_ISREG(os.fstat(fd).st_mode):
            raise ValueError("Not a regular file")
        raw = stream.read(1048577)
    if len(raw) > 1048576 or b"\0" in raw:
        raise ValueError("Binary or larger than 1 MiB")
    return raw.decode("utf-8")


def packaged(path):
    tools = {"dpkg-query": "-S", "rpm": "-qf", "apk": "--who-owns", "pacman": "-Qo"}
    tool = shutil.which(package_tool, path="/usr/bin:/bin:/sbin:/usr/sbin") if package_tool else None
    if not tool:
        return False
    cmd = [tool] + (["info"] if package_tool == "apk" else [])
    try:
        return subprocess.run(cmd + [tools[package_tool], str(path)], timeout=4,
                              stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL).returncode == 0
    except (OSError, subprocess.TimeoutExpired):
        return False


# Scan sources
candidates = {}
home = Path.home()


def offer(path, kind):
    if len(candidates) >= 1000 or path.name.startswith("."):
        return
    if not path.is_symlink() and path.is_file() and str(path).isprintable():
        candidates.setdefault(path, kind)


def folder(root, patterns, kind):
    root = Path(root)
    if root.is_symlink() or not root.is_dir():
        return
    for pattern in patterns:
        for path in sorted(root.glob(pattern)):
            offer(path, kind)


if "jobs" in sources:
    if platform == "macOS":
        for root in [home / "Library/LaunchAgents", "/Library/LaunchAgents", "/Library/LaunchDaemons"]:
            folder(root, ["*.plist"], "Service")
    else:
        if "@INIT@" != "openrc":
            for root in ["/etc/systemd/system", home / ".config/systemd/user"]:
                folder(root, ["*.service", "*.timer", "*.service.d/*.conf", "*.timer.d/*.conf"], "Service")
        if "@INIT@" != "systemd":
            folder("/etc/init.d", ["*"], "Service")
if "cron" in sources:
    offer(Path("/etc/crontab"), "Scheduled job")
    if platform == "Linux":
        for suffix in ["d", "hourly", "daily", "weekly", "monthly"]:
            folder("/etc/cron." + suffix, ["*"], "Scheduled job")
        folder("/etc/periodic", ["*/*"], "Scheduled job")
    command = shutil.which("crontab", path="/usr/bin:/bin")
    if command:
        table = subprocess.run([command, "-l"], capture_output=True, timeout=10)
        if table.returncode == 0 and table.stdout:
            candidates["User crontab"] = "Scheduled job"
        elif table.returncode:
            print("No readable user crontab.")
if "local" in sources:
    for root in ["/usr/local/bin", home / "bin" if platform == "macOS" else "/usr/local/sbin"]:
        folder(root, ["*.sh", "*.bash", "*.zsh", "*.py", "*.pl", "*.rb", "*.fish"], "Script")


def references(path, body):
    # Only offer simple absolute script paths. Never evaluate commands.
    if str(path).endswith(".plist"):
        try:
            plist = plistlib.loads(body.encode())
            if isinstance(plist, dict) and isinstance(plist.get("Program"), str):
                yield plist["Program"]
            args = plist.get("ProgramArguments", []) if isinstance(plist, dict) else []
            if isinstance(args, list):
                yield from (arg for arg in args[:2] if isinstance(arg, str))
        except Exception:
            return
    else:
        for line in body.splitlines():
            line = line.strip()
            if not line or line.startswith("#"):
                continue
            if str(path).endswith((".service", ".conf")) and "/systemd/" in str(path):
                match = re.match(r"Exec(Start|StartPre|StartPost|Stop|StopPost|Reload|Condition)\s*=\s*[-+:!]*(.*)", line)
                if not match:
                    continue
                line = match.group(2)
            elif str(path) == "/etc/crontab" or str(path).startswith("/etc/cron.d/") or path == "User crontab":
                fields = (1 if line.startswith("@") else 5) + int(path != "User crontab")
                columns = line.split(None, fields)
                if len(columns) <= fields or "=" in columns[0]:
                    continue
                line = columns[-1]
            if any(c in line for c in "$|&;<>*?" + chr(96)):
                continue
            try:
                words = shlex.split(line)
            except ValueError:
                continue
            if not words:
                continue
            interpreter = Path(words[0]).name in ("sh", "bash", "zsh", "ksh", "python", "python3", "perl", "ruby", "fish")
            index = int(interpreter)
            if index < len(words):
                yield words[index]


def choose(options):
    items = list(options)
    if not items:
        return []
    for number, item in enumerate(items, 1):
        print(number, ascii(str(item)))
    answer = ask("Enter file numbers separated by spaces. Enter alone skips these files.")
    selected = set(answer.split())
    return [p for n, p in enumerate(items, 1) if str(n) in selected]


# Suggested entries use only the selected files. Paths are never executed.
def suggestions(files):
    by_path = {f["path"]: f for f in files}
    kinds = {str(path): kind for path, kind in {**candidates, **linked}.items()}
    overrides = {}
    for path in by_path:
        parent = str(Path(path).parent)
        if parent.endswith((".timer.d", ".service.d")):
            overrides.setdefault(parent[:-2], []).append(path)
            kinds[path] = "Config change"

    def priority(path):
        if kinds[path] == "Service" and path.endswith(".timer"):
            return 0
        if kinds[path] in ("Scheduled job", "Service"):
            return 1
        return 2

    def setting(path, key):
        values = re.findall(r"(?m)^[ \t]*" + key + r"[ \t]*=(.*)$", by_path[path]["contents"].lstrip("\ufeff"))
        return values[-1].strip() if values else None

    used = set()
    for path in sorted(by_path, key=priority):
        if path in used:
            continue
        kind = kinds[path]
        parts = [path] + sorted(overrides.get(path, []))
        if priority(path) == 0:
            kind = "Scheduled job"
            target = Path(path).stem + ".service"
            for part in parts:
                value = setting(part, "Unit")
                if value is not None:
                    target = value
            if target.endswith(".service") and Path(target).name == target:
                service = str(Path(path).with_name(target))
                if kinds.get(service) == "Service" and service in by_path:
                    parts += [service] + sorted(overrides.get(service, []))
        title = Path(path).name
        if kinds[path] == "Service" and path.endswith((".timer", ".service")):
            for part in parts:
                description = setting(part, "Description")
                if description:
                    title = description
                    break
        group = dict.fromkeys(parts[:100])
        for part in parts[:100]:
            if kinds[part] == "Script":
                continue
            for ref in references(part, by_path[part]["contents"]):
                if len(group) >= 100:
                    break
                if kinds.get(ref) == "Script" and ref in by_path:
                    group[ref] = None
        used.update(group)
        yield dict(title=title[:255], type=kind, files=[by_path[p]["id"] for p in group])


files = []
issues = []
linked = {}
for options in (candidates, linked):
    if options is linked and linked:
        print("Scripts referenced by your selection")
    for path in choose(options):
        try:
            if isinstance(path, Path) and packaged(path):
                raise ValueError("Installed by a package")
            body = text(path) if isinstance(path, Path) else table.stdout.decode("utf-8")
            if "\0" in body or len(body.encode()) > 1048576:
                raise ValueError("Binary or larger than 1 MiB")
        except (OSError, ValueError, RuntimeError) as error:
            print("Skipped", ascii(str(path)), ascii(str(error)))
            issues.append({"path": str(path), "reason": "packaged" if str(error) == "Installed by a package" else "unreadable"})
            continue
        files.append(dict(id=str(len(files)), path=str(path), contents=body, package="unknown"))
        if sum(len(f["contents"].encode()) for f in files) > 8388608:
            sys.exit("Choose fewer files. The report must fit in 8 MiB.")
        if "linked" in sources and options[path] != "Script":
            for ref in references(path, body):
                if re.fullmatch(r"/[^@\r\n\0]+\.(sh|py|pl|rb|bash|zsh|fish)", ref) and Path(ref) not in candidates:
                    if len(linked) + len(candidates) < 1000 and len(ref.encode()) < 1024 and all(len(p.encode()) <= 255 for p in Path(ref).parts) and Path(ref).is_file():
                        linked[Path(ref)] = "Script"

# Results
if not files:
    sys.exit("No files selected or readable. Nothing saved or sent.")
for f in files:
    print("Included", ascii(f["path"]))
report = dict(format="acornkeep.scan", version=1, files=files, suggestions=list(suggestions(files)), issues=issues,
              scanned_at=datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
              machine=dict(hostname=machine, platform=platform))
data = json.dumps(report, ensure_ascii=False).encode()
if len(data) > 8388608:
    sys.exit("Choose fewer files. The report must fit in 8 MiB.")
print("The report contains full file text and may include passwords.")
if ask("Show the exact JSON here? [y/N]").lower() == "y":
    print(json.dumps(report, ensure_ascii=True, indent=2))
