#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
tool="$(command -v fnpack)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$work"
"$tool" create fnsync
cd fnsync
cat > manifest <<'EOF'
appname=fnsync
version=0.0.1
display_name=FnSync
desc=只读安装验证与文件比较原型
platform=x86
source=thirdparty
maintainer=FnSync
maintainer_url=https://github.com/Xiaofoxx/FnSync
desktop_uidir=ui
desktop_applaunchname=fnsync.main
ctl_stop=true
service_port=18765
disable_authorization_path=false
EOF
mkdir -p app/ui/images cmd config
install -m 755 "$root/dist/fnsync" app/fnsync
cat > app/ui/config <<'EOF'
{".url":{"fnsync.main":{"title":"FnSync","icon":"images/icon_{0}.png","type":"iframe","protocol":"http","port":"18765","url":"/","allUsers":false}}}
EOF
cp ICON.PNG app/ui/images/icon_64.png
cp ICON_256.PNG app/ui/images/icon_256.png
cat > config/privilege <<'EOF'
{"defaults":{"run-as":"package"}}
EOF
cat > cmd/main <<'EOF'
#!/bin/sh
set -eu
pidfile="$TRIM_PKGVAR/fnsync.pid"
bin="$TRIM_APPDEST/fnsync"
running() {
  [ -f "$pidfile" ] || return 1
  p=$(cat "$pidfile")
  case "$p" in ''|*[!0-9]*) return 1;; esac
  [ "$(readlink "/proc/$p/exe" 2>/dev/null)" = "$(readlink -f "$bin")" ]
}
case "${1:-}" in
 start)
  running && exit 0
  mkdir -p "$TRIM_PKGVAR"
  # Installation probe: scan intentionally disabled until authentication is implemented.
  nohup "$bin" --listen 0.0.0.0:18765 >"$TRIM_PKGVAR/service.log" 2>&1 </dev/null &
  echo $! > "$pidfile"
  sleep 1
  running || exit 1
  ;;
 stop)
  if running; then
    kill "$p"
    for i in 1 2 3 4 5; do running || break; sleep 1; done
    running && exit 1
  fi
  rm -f "$pidfile"
  ;;
 status) running || exit 3;;
 restart) "$0" stop; "$0" start;;
 *) exit 1;;
esac
EOF
chmod +x cmd/main
for f in install_init install_callback upgrade_init upgrade_callback uninstall_init uninstall_callback config_init config_callback; do
 printf '#!/bin/sh\nexit 0\n' > "cmd/$f"
 chmod +x "cmd/$f"
done
if "$tool" build --help | grep -q -- --nosign; then
 "$tool" build --nosign
else
 "$tool" build
fi
find "$work" -name '*.fpk' -type f -exec cp {} "$root/dist/FnSync-0.0.1-x86_64.fpk" \;
test -s "$root/dist/FnSync-0.0.1-x86_64.fpk"
cd "$root/dist"
sha256sum FnSync-0.0.1-x86_64.fpk > SHA256SUMS.txt
