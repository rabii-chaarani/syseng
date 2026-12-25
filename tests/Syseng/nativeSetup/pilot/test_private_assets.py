"""Offline tests only. No installer activation, login prompt or live job."""
import hashlib
import plistlib
import unittest
import os
import subprocess
from pathlib import Path
from tempfile import TemporaryDirectory

import private_assets as assets


class TestPrivateAssets(unittest.TestCase):
    def test_fixed_system_job(self):
        job = plistlib.loads(assets.job_bytes())
        self.assertEqual(job["Label"], "local.syseng.codebasegraph.needs")
        self.assertEqual(job["ProgramArguments"], ["/private/var/db/syseng-codebasegraph-install/bootstrap"])
        self.assertEqual(job["MachServices"], {job["Label"]+".adapter": True, job["Label"]+".host": True})
        self.assertFalse(job["KeepAlive"])
        self.assertTrue(job["RunAtLoad"])
        self.assertTrue(job.get("LaunchOnlyOnce"))
        self.assertEqual(job["Umask"], 0o077)
        self.assertNotIn("EnvironmentVariables", job)

    def test_only_reviewed_regular_bytes(self):
        with TemporaryDirectory() as d:
            work = Path(d).resolve()
            source, copy = work/"source", work/"copy"
            source.write_bytes(b"expected")
            digest = hashlib.sha256(source.read_bytes()).hexdigest()
            assets.copy_pinned(source, copy, digest)
            self.assertEqual(copy.read_bytes(), b"expected")
            source.write_bytes(b"different")
            with self.assertRaises(ValueError):
                assets.copy_pinned(source, work/"other", digest)
            with self.assertRaises(FileExistsError):
                assets.copy_pinned(copy, copy, digest)
            link = work/"alias"
            link.symlink_to(copy)
            with self.assertRaises(ValueError):
                assets.copy_pinned(link, work/"unsafe", digest)

    def test_refuse_extra_files_and_missing_roles(self):
        self.assertEqual(set(assets.ROLES), {"installer","bootstrap","controller","broker","engineer","bridge","adapter","host"})
        with TemporaryDirectory() as d:
            with self.assertRaises(ValueError):
                assets.manifest(Path(d))

    def test_retirement_never_looks_like_a_fresh_mac(self):
        text = (assets.ROOT/"src/Syseng/nativeSetup/pilot/private_install.sh").read_text()
        guard = text[text.index("for path in "):text.index("done", text.index("for path in "))+4]
        with TemporaryDirectory() as d:
            base = Path(d)/"pilot"
            roots = [str(base)+"-"+key for key in ("install","needs","authority","controller")]
            def check():
                return subprocess.run(["/bin/sh","-c",'base=$1; root=$2; data=$3; authority=$4; controller=$5; '+guard,
                                       "check",str(base),*roots]).returncode
            self.assertEqual(check(),0)
            archive=Path(str(base)+"-retired-7fecbb57")
            archive.symlink_to(Path(d)/"missing")
            self.assertEqual(check(),73)
            archive.unlink()
            archive.mkdir()
            for root in roots:
                Path(root).mkdir()
            for root in reversed(roots):
                Path(root).rename(archive/Path(root).name)
                self.assertEqual(check(),73)

    def test_installer_is_fresh_and_pinned(self):
        source = Path(__file__).resolve().parents[4]/"src/Syseng/nativeSetup/pilot/private_install.sh"
        text = source.read_text()
        self.assertEqual(text.count("@stage@"), 1)
        self.assertEqual(text.count("@verified-files@"), 1)
        for name in ("installer","bootstrap","controller","engineer","bridge","host","adapter","broker"):
            self.assertIn(name,assets.ROLES)
        self.assertIn("syseng-codebasegraph-needs", text)
        self.assertNotIn("syseng-native-test-407",text)
        self.assertNotIn("rm -",text)
        self.assertIn("effect.lock",text)
        subprocess.run(["/bin/sh","-n",source],check=True)
        if os.geteuid()!=0:
            self.assertEqual(subprocess.run(["/bin/sh",source]).returncode,77)

    def test_durations_and_build_isolation(self):
        for invalid in ["0s","unlimited","2562048h","9223372037s","10000000000000000000000000m"]:
            with self.assertRaises(ValueError):
                assets.duration(invalid)
        self.assertEqual(assets.duration("2m"),120)
        env = assets.build_env()
        self.assertEqual(env["GOPROXY"],"off")
        self.assertEqual(env["GOSUMDB"],"off")
        self.assertEqual(env["GOTOOLCHAIN"],"local")
        self.assertEqual(env["GOENV"],"off")
        self.assertNotIn("CGO_CFLAGS",env)
        self.assertNotIn("GOFLAGS",env)

    def test_privileged_transfer(self):
        source = Path(__file__).resolve().parents[4]/"src/Syseng/nativeSetup/pilot/private_install.sh"
        text=source.read_text()
        self.assertNotIn('install -o 0',text)
        self.assertIn('O_NOFOLLOW',text)
        self.assertIn('O_EXCL',text)
        self.assertIn('sysread',text)
        self.assertLess(text.index("sysread"),text.index('mkdir -m 700 "$root"'))
        self.assertIn('/usr/bin/env -i',text)

    @unittest.skipUnless(os.geteuid()==501, "desktop-only offline copy test")
    def test_only_bounded_reviewed_bytes_are_transferred(self):
        source = assets.ROOT/"src/Syseng/nativeSetup/pilot/private_install.sh"
        program = source.read_text().split("<<'PREFLIGHT'\n",1)[1].split("\nPREFLIGHT",1)[0]
        body = b"a" * 70000
        expected = hashlib.sha256(body).hexdigest()
        script = program.replace("@verified-files@",f"0 {len(body)} {expected}")+"\n"
        from tempfile import NamedTemporaryFile
        for name, content in [("exact",body),("altered",b"b"*len(body)),("short",body[:-1]),("extra",body+b"a")]:
            with self.subTest(name=name), NamedTemporaryFile(dir="/private/tmp",prefix="n1-assets-") as f, TemporaryDirectory() as vault:
                f.write(content)
                f.flush()
                run = subprocess.run(["/usr/bin/perl","-",f.name,vault],input=script,text=True,
                                     env={"PATH":"/usr/bin:/bin","LC_ALL":"C"},capture_output=True)
                self.assertEqual(run.returncode==0,name=="exact",run.stderr)
                if name=="exact":
                    self.assertEqual((Path(vault)/"0").read_bytes(),body)

if __name__ == "__main__":
    unittest.main()
