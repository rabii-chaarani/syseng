#!/bin/sh
# Pre-service layout for the native macOS acceptance installation.
# The administrator executes reviewed literal bytes in a clean environment.
# This program neither loads an executable nor authorizes a project.
set -eu
umask 077
export PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C
cd /
root=/private/var/db/syseng-native-test-407
owner=0
minimum_kib=1048576
test "$#" -eq 1
case "$1" in prepare|check|retire) ;; *) exit 64 ;; esac
test "$(/usr/bin/id -u)" = "$owner"
for parent in / /private /private/var /private/var/db; do
    test ! -L "$parent"
    test "$(/usr/bin/stat -f '%u:%Lp' "$parent")" = 0:755
    test "$(/bin/ls -lde "$parent" | /usr/bin/wc -l)" -eq 1
done
test ! -L "$root"
cd -P "$root"
test "$(/bin/pwd -P)" = "$root"
device=$(/usr/bin/stat -f '%d' .)
for dir in . controller journal records backup; do
    test -d "$dir" && test ! -L "$dir" || exit 65
    test "$(/usr/bin/stat -f '%u:%Lp:%d' "$dir")" = "$owner:700:$device"
    test "$(/bin/ls -lde "$dir" | /usr/bin/wc -l)" -eq 1
done
for file in bootstrap-ready controller/lease; do
    test -f "$file" && test ! -L "$file" || exit 65
    test "$(/usr/bin/stat -f '%u:%Lp:%l:%d' "$file")" = "$owner:600:1:$device"
    test "$(/bin/ls -lde "$file" | /usr/bin/wc -l)" -eq 1
done
/usr/bin/printf 'native407\n' | /usr/bin/cmp - bootstrap-ready
if test "$1" = prepare; then
    free=$(/bin/df -k . | /usr/bin/awk 'END {print $4}')
    test "$free" -ge "$minimum_kib"
fi

# Retain the file across all operations. No path supplied by a caller is
# interpreted as a file or command. The root is exclusive to the installer.
exec /usr/bin/lockf -ks -t 0 controller/lease /bin/sh -eu -c '
    expected="$1"
    action="$2"
    release="syseng-native-407 layout-v1 model=7a1e04544841ce7396ad565764ac488ce709daf28ef9d9e3537d6a4d2403b7fd"
    # A copied marker cannot authorize a replacement directory. This
    # inventory is for empty staging only, never a runtime trust token.
    inventory() {
        /usr/bin/printf "%s\n" "$release"
        /usr/bin/stat -f "%N %d:%i" . deployment deployment/bin deployment/run
    }
    if test "$action" = prepare; then
        /bin/mkdir -m 700 deployment
        /bin/mkdir -m 700 deployment/bin deployment/run
        set -C
        recorded=$(inventory)
        /usr/bin/printf "%s\n" "$recorded" > deployment/release
    fi
    check_path() {
        test ! -L "$1"
        test "$(/usr/bin/stat -f "%u:%Lp:%d" "$1")" = "$expected:$2:$3"
        test "$(/bin/ls -lde "$1" | /usr/bin/wc -l)" -eq 1
    }
    for dir in deployment deployment/bin deployment/run; do
        test -d "$dir"
        check_path "$dir" 700 "$3"
    done
    test -f deployment/release
    check_path deployment/release 600 "$3"
    test "$(/usr/bin/stat -f "%l" deployment/release)" -eq 1
    live=$(inventory)
    /usr/bin/printf "%s\n" "$live" | /usr/bin/cmp - deployment/release
    listing=$(/usr/bin/find deployment -mindepth 1 -print)
    test "$(/usr/bin/printf "%s\n" "$listing" | /usr/bin/wc -l)" -eq 3
    # Retirement applies only to the virgin pre-service layout. Require an
    # exact inventory before deleting even the release marker.
    if test "$action" = retire; then
        /bin/rmdir deployment/run deployment/bin
        /bin/rm deployment/release
        /bin/rmdir deployment
    fi
    echo "layout $action complete"
' native-layout "$owner" "$1" "$device"
