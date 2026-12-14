"""Run disposable, user-domain XPC qualification on Darwin arm64."""
import os
import plistlib
import re
import secrets
import shutil
import signal
import sqlite3
import subprocess
import tempfile
import time
import json
from pathlib import Path
from verify_provision import overlay, ROOT, HERE

def output(*args):
    return subprocess.check_output(args, text=True, stderr=subprocess.STDOUT)

def require(value, reason):
    if not value:
        raise RuntimeError(reason)

def signed(binary, dest, name):
    shutil.copyfile(binary, dest)
    dest.chmod(0o700)
    output('/usr/bin/codesign','--force','--sign','-','--timestamp=none','-i',name,dest)
    output('/usr/bin/codesign','--verify','--strict',dest)
    return re.search(r'^CDHash=([0-9a-f]{40})$',output('/usr/bin/codesign','-dvvv',dest),re.M)[1]

def inspect_stores(d):
    checks = {
        'journal': 'select count(*)=1 and count(retained)=0 from first_needs',
        'control': 'select count(*)=1 and count(spent)=0 and count(receipt)=0 from activation',
        'records': """select count(*) from project_records where record_type in
         ('design','design-version','uc01-draft-stage-schedule','uc01-first-settlement','uc01-first-consumed')"""}
    for store,query in checks.items():
        with sqlite3.connect((d/store/'state.sqlite').as_uri()+'?mode=ro',uri=True) as db:
            require(db.execute(query).fetchone()[0] == (0 if store=='records' else 1),store)
    print('independent read verified no reservation, spend or Design')

def absent(target):
    r=subprocess.run(['/bin/launchctl','print',target],capture_output=True,text=True)
    return r.returncode!=0 and 'Could not find service' in r.stderr+r.stdout

def exercise(binary, git, mode, d):
    label='local.syseng.q'+secrets.token_hex(10)
    domain='gui/'+str(os.geteuid())
    target=domain+'/'+label
    for store in ('records','journal','control'):
        (d/store).mkdir(mode=0o700)
    log=d/'out'
    plist=d/'job.plist'
    hashes=[signed(binary,d/name,label+'.'+name) for name in ('broker','role0','role1')]
    require(len(set(hashes))==3,'role pins')
    print(label,mode or 'dual',hashes,flush=True)
    env=dict(MACH_ROOT=str(d),LABEL=label,BROKER_HASH=hashes[0],HASHrole0=hashes[1],
             HASHrole1=hashes[2],NEGATIVE=mode,SYSENG_TEST_PROJECT_GIT=str(git),TMPDIR='/private/tmp')
    job=dict(Label=label,RunAtLoad=True,KeepAlive=False,Umask=0o077,
             ProgramArguments=[str(d/'broker'),'-test.run=^TestMachBroker$','-test.v','-test.timeout=40s'],
             EnvironmentVariables=env,StandardOutPath=str(log),StandardErrorPath=str(log),
             MachServices={label+'.role0':True,label+'.role1':True})
    plist.write_bytes(plistlib.dumps(job))
    require(absent(target),'preexisting service or unknown launchd state')
    pids=[]
    try:
        subprocess.run(['/bin/launchctl','bootstrap',domain,plist],check=True,timeout=10)
        for _ in range(430):
            data=log.read_text() if log.exists() else ''
            m=re.search(r'launched (\d+) (\d+) (\d+)',data)
            if m and not pids:
                pids=list(m.groups())
                require(len(set(pids))==3 and 'pid = '+pids[0]+'\n' in output('/bin/launchctl','print',target),'launch pid')
                for i,pid in enumerate(pids):
                    uid,ppid,path=output('/bin/ps','-p',pid,'-o','uid=,ppid=,comm=').strip().split(None,2)
                    require(int(uid)==os.geteuid() and (not i or ppid==pids[0]) and
                            path==str(d/('broker','role0','role1')[i]),'identity '+path)
                (d/'checked').touch()
            if '\nPASS\n' in data or 'FAIL' in data: break
            time.sleep(.1)
        require(pids and '\nPASS\n' in data,'job failed')
        if mode and mode!='duplicate':
            require('terminal refusal '+mode in data and not (d/'records'/'state.sqlite').exists(),'negative')
        else:
            control='terminal duplicate refusal' if mode else 'replay and loss refused'
            require('gateway denied closed' in data and control in data,'controls')
            inspect_stores(d)
    finally:
        if log.exists(): print(log.read_text(),flush=True)
        if not absent(target):
            subprocess.run(['/bin/launchctl','bootout',target],check=True,timeout=10)
        for _ in range(60):
            if absent(target) and all(subprocess.run(['/bin/ps','-p',pid],capture_output=True).returncode==1 for pid in pids):
                print('verified teardown',target,flush=True)
                break
            time.sleep(.1)
        else: raise RuntimeError('unconfirmed teardown '+target)

if __name__=='__main__':
    os.umask(0o077)
    signal.signal(signal.SIGTERM,signal.default_int_handler)
    git=Path(os.environ['SYSENG_TEST_PROJECT_GIT']).resolve(strict=True)
    with tempfile.TemporaryDirectory(dir='/private/tmp') as tmp:
        tmp=Path(tmp)
        mapping=overlay()
        mapping['Replace'][str(ROOT/'src/Syseng/broker/mach_test.go')]=str(HERE/'mach.go.txt')
        manifest=tmp/'test.json'
        manifest.write_text(json.dumps(mapping))
        binary=tmp/'test'
        subprocess.run(['go','test','-race','-mod=readonly','-overlay',manifest,'-c','-o',binary,'./src/Syseng/broker'],cwd=ROOT,check=True)
        for mode in ('duplicate','','instance','code','mac'):
            with tempfile.TemporaryDirectory(dir=tmp) as d:
                exercise(binary,git,mode,Path(d))
