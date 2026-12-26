#!/bin/sh
# Render the fixed paths and artifact digests with tests/Syseng/nativeSetup/pilot/verify.py.
# One system-domain launch rehearsal. Never provision or open project records.
set -eu
umask 077
export PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C
cd /
stage='@stage@'
root=/private/var/db/syseng-codebasegraph-pilot
label=local.syseng.codebasegraph.pilot
target="system/$label"
test "$#" -eq 0 && test "$(id -u)" = 0 || exit 77
test "$(id -u _syseng_test):$(id -g _syseng_test)" = 461:461
test "$(id -u _syseng_ctl):$(id -g _syseng_ctl)" = 462:462
test "$(stat -f %u /dev/console)" = 501
for parent in / /private /private/var /private/var/db; do
    test ! -L "$parent"
    test "$(stat -f '%u:%Lp' "$parent")" = 0:755
done

absent() {
    if report=$(launchctl print "$target" 2>&1); then return 1; fi
    case "$report" in *'Could not find service'*) return 0;; *) return 1;; esac
}
absent
# mkdir is exclusive, including against another concurrent installer.
mkdir -m 700 "$root"
phase=install
cleanup() {
    status=$?
    trap - EXIT HUP INT TERM
    if test "$status" != 0; then
        echo "Pilot rehearsal stopped during $phase" >&2
        if test -f "$root/errors.log"; then
            grep -E '^SYSENG_PILOT_REFUSED (bootstrap|controller|host|adapter|broker)\.[a-z-]{1,48}$' "$root/errors.log" | head -5 >&2 || :
        fi
    fi
    if test "$phase" != install && ! absent; then
        launchctl print "$target" | grep -Fq "path = $root/job.plist" || exit 70
        launchctl bootout "$target" || exit 70
    fi
    absent || exit 70
    n=0
    while :; do
        live=$(ps -axo comm=) || exit 70
        if ! printf '%s\n' "$live" | grep -Fq "$root/"; then break; fi
        n=$((n+1))
        test "$n" -lt 80 || exit 70
        sleep 0.1
    done
    for f in bootstrap controller broker host adapter job.plist run.log errors.log observed; do
        if test -f "$root/$f"; then unlink "$root/$f"; fi
    done
    rmdir "$root"
    echo "Verified system job and process teardown" >&2
    exit "$status"
}
trap cleanup EXIT
trap 'exit 71' HUP INT TERM

install_pinned() {
    file="$1"
    test ! -L "$stage/$file" && test -f "$stage/$file" || exit 65
    install -o root -g wheel -m 0555 "$stage/$file" "$root/$file"
    test "$(shasum -a 256 "$root/$file" | cut -d ' ' -f1)" = "$2"
    if test "$file" != job.plist; then
        codesign --verify --strict -R "=identifier \"$label.$file\"" "$root/$file"
    fi
}
install_pinned bootstrap @bootstrap@
install_pinned controller @controller@
install_pinned broker @broker@
install_pinned host @host@
install_pinned adapter @adapter@
install_pinned job.plist @job.plist@
chmod 0444 "$root/job.plist"
: > "$root/run.log"
: > "$root/errors.log"
chmod 0755 "$root"
phase=bootstrap
launchctl bootstrap system "$root/job.plist"
phase=enrollment
n=0
until grep -Eq '^SYSENG_PILOT_PIDS [0-9]+ [0-9]+ [0-9]+ [0-9]+$' "$root/run.log"; do
    n=$((n+1))
    test "$n" -lt 200 || exit 75
    sleep 0.1
done
read -r marker broker controller host adapter < "$root/run.log"
phase=identity
test "$marker" = SYSENG_PILOT_PIDS
launchctl print "$target" | grep -Eq "^[[:space:]]*pid = $broker$"
verify_peer() {
    observed=$(ps -p "$1" -o uid=,gid=,comm=)
    expected="$2 $3 $root/$4"
    test "$(printf '%s\n' "$observed" | awk '{$1=$1; print}')" = "$expected"
}
verify_peer "$broker" 461 461 broker
verify_peer "$controller" 462 462 controller
verify_peer "$host" 501 20 host
verify_peer "$adapter" 501 20 adapter
test "$host" != "$adapter"
echo "Verified launchd broker PID and four installed process identities"
phase=transport
(umask 022; set -C; : > "$root/observed")
n=0
while ! grep -qx SYSENG_PILOT_VERIFIED "$root/run.log"; do
    n=$((n+1))
    test "$n" -lt 450 || exit 75
    sleep 0.1
done
test "$(grep -cx SYSENG_PILOT_VERIFIED "$root/run.log")" = 1
test "$(grep -Ec '^SYSENG_PILOT_PIDS [0-9]+ [0-9]+ [0-9]+ [0-9]+$' "$root/run.log")" = 1
grep -E '^SYSENG_PILOT_(VERIFIED|PIDS )' "$root/run.log"
