#!/bin/sh
# Render with private_assets.py. Only the reviewed literal script and
# matching assets are eligible for this one-Mac installation.
set -eu
umask 077
export PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C
cd /
test "$#" = 0 && test "$(id -u)" = 0 && test "$(id -g)" = 0 || exit 77
input='@stage@'
test "$(stat -f '%u:%g:%Lp' /private/tmp)" = 0:0:777
test -k /private/tmp
test ! -L /private/tmp
test "$(id -u _syseng_test):$(id -g _syseng_test)" = 461:461
test "$(id -u _syseng_ctl):$(id -g _syseng_ctl)" = 462:462
test "$(stat -f '%u' /dev/console)" = 501
engineer=$(id -un 501)
test "$(id -u "$engineer"):$(id -g "$engineer")" = 501:20
for parent in / /private /private/var /private/var/db; do
    test ! -L "$parent"
    test "$(stat -f '%u:%g:%Lp' "$parent")" = 0:0:755
    test "$(ls -lde "$parent" | wc -l)" -eq 1
done
base=/private/var/db/syseng-codebasegraph
root=$base-install
data=/private/var/db/syseng-codebasegraph-needs
authority=$base-authority
controller=$base-controller
if status=$(launchctl print system/local.syseng.codebasegraph.needs 2>&1); then exit 73; fi
case "$status" in *'Could not find service'*) ;; *) exit 73 ;; esac
for path in "$root" "$data" "$authority" "$controller" "$base-retired-7fecbb57"; do
    test ! -e "$path" && test ! -L "$path" || exit 73
done

# Use only a reviewed literal command under /usr/bin/env -i. Never
# execute a desktop-owned file or inherit Perl or shell startup settings.
vault=$(mktemp -d /private/tmp/syseng-custody.XXXXXXXX)
test "$(stat -f '%u:%g:%Lp' "$vault")" = 0:0:700
test "$(ls -lde "$vault" | wc -l)" -eq 1
/usr/bin/env -i PATH=/usr/bin:/bin LC_ALL=C /usr/bin/perl - "$input" "$vault" <<'PREFLIGHT'
use strict;
use warnings;
use Fcntl qw(:DEFAULT :mode);
use Digest::SHA;
my ($input,$vault) = @ARGV;
die unless $input =~ m{^/private/tmp/n1-assets-[A-Za-z0-9_]+$};
sysopen(my $in, $input, O_RDONLY | O_NOFOLLOW | O_NONBLOCK) or die;
my @st = stat($in);
die unless @st && S_ISREG($st[2]) && ($st[2] & 07777) == 0600 &&
    $st[3] == 1 && $st[4] == 501;
my $total = 0;
while (<DATA>) {
    chomp;
    my ($ordinal,$size,$expected) = split / /;
    die unless $ordinal =~ /^[0-9]+$/ && $size =~ /^[0-9]+$/ && $expected =~ /^[a-f0-9]{64}$/;
    $total += $size;
    die if $total > $st[7];
    sysopen(my $out,"$vault/$ordinal",O_WRONLY | O_NOFOLLOW | O_CREAT | O_EXCL,0600) or die;
    my $hash = Digest::SHA->new(256);
    while ($size) {
        my $n = sysread($in,my $bytes,$size < 65536 ? $size : 65536);
        die unless $n;
        $hash->add($bytes);
        my $w = syswrite($out,$bytes);
        die unless defined($w) && $w==$n;
        $size-=$n;
    }
    close($out) or die;
    die unless $hash->hexdigest eq $expected;
}
die unless $total==$st[7] && $total>0;
close($in) or die;
__DATA__
@verified-files@
PREFLIGHT

# A failed or interrupted install stays closed for reconciliation. Never
# replace, automatically repair or delete an earlier installation.
mkdir -m 700 "$root" "$data" "$authority" "$controller"
mkdir -m 700 "$root/admin" "$root/private" "$root/desktop" "$root/run" "$root/review"
mkdir -m 700 "$data/records" "$data/journal" "$data/activation" "$data/scratch"
model=$data/model.git
mkdir -m 700 "$model" "$model/objects" "$model/refs"
mkdir -m 700 "$model/objects/info" "$model/objects/pack" "$model/refs/heads" "$model/refs/tags"

# The renderer emits only fixed relative names and SHA-256 literals.
pinned() {
    source=$vault/$1
    dest=$2
    test ! -L "$source" && test -f "$source" || exit 65
    test ! -e "$dest" && test ! -L "$dest" || exit 73
    mv "$source" "$dest"
    test "$(shasum -a 256 "$dest" | cut -d ' ' -f1)" = "$3"
    test "$(stat -f '%u:%g:%l' "$dest")" = 0:0:1
    test "$(ls -lde "$dest" | wc -l)" -eq 1
    chmod "$4" "$dest"
    test "$(stat -f '%Lp' "$dest")" = "${4#0}"
}
@destinations@
rmdir "$vault"
unset vault
for role in installer bootstrap controller engineer adapter host broker bridge; do
    codesign --verify --strict -R "=identifier \"local.syseng.codebasegraph.needs.$role\"" "$root/$role"
done
for dir in "$authority" "$controller" "$data/activation" "$data/journal"; do
    tmutil addexclusion "$dir"
    tmutil isexcluded "$dir" | grep -Fq '[Excluded]'
done
chgrp -R 461 "$model"
find "$model" -type d -exec chmod 0550 {} +
find "$model" -type f -exec chmod 0440 {} +
set -C
: > "$data/effect.lock"
chgrp 461 "$data" "$data/effect.lock"
chmod 0440 "$data/effect.lock"
chown 461:461 "$data/records" "$data/activation" "$data/journal" "$data/scratch" "$root/review"
chown 462:462 "$root/run" "$controller/expected.json" "$controller"
chown 501:20 "$root/desktop"
for dir in "$root/run" "$root/review" "$root/private"; do
    chmod +a "user:$engineer allow search" "$dir"
done
chmod 0710 "$data"
chmod 0755 "$authority" "$root"
exec /usr/bin/env -i PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C "$root/installer"
