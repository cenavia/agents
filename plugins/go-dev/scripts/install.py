import pathlib
import shutil
import sys

home = pathlib.Path.home()
root = pathlib.Path(__file__).resolve().parents[1]
paths = {
    "codex": home / ".agents" / "skills",
    "claude-code": home / ".claude" / "skills",
    "cursor": home / ".cursor" / "skills",
    "opencode": home / ".config" / "opencode" / "skills",
}
if len(sys.argv) != 2 or sys.argv[1] not in paths:
    raise SystemExit("Usage: install.py codex|claude-code|cursor|opencode")

manifest = root / ".claude-plugin" / "plugin.json"
if not manifest.is_file():
    raise SystemExit("Missing .claude-plugin/plugin.json")

base = home / ".go-dev" / "1.0.0"
dest = paths[sys.argv[1]]
# Copy each skill with local support files so relative references are not dependent on symlink resolution.
# Retain one versioned package and symlink each skill. Never overwrite existing paths.
if base.exists() and (base / ".claude-plugin" / "plugin.json").read_bytes() != manifest.read_bytes():
    raise SystemExit("Version collision")
if not base.exists():
    shutil.copytree(root, base)
dest.mkdir(parents=True, exist_ok=True)
for s in (base / "skills").iterdir():
    if not s.is_dir():
        continue
    target = dest / s.name
    if target.is_symlink() and target.resolve() == s.resolve():
        continue
    if target.exists() or target.is_symlink():
        print("SKIP existing", target)
        continue
    target.symlink_to(s, target_is_directory=True)
print("Global skills linked in", dest, "; restart agent and verify discovery.")
