"""Check the administrator-observed four-process native enrollment run."""
from pathlib import Path
import re
import sys

def require(value, reason):
    if not value:
        raise ValueError(reason)

def main(run):
    for step in ('launch', 'postflight'):
        require((run/(step+'.exit')).read_text().strip()=='0',step)
    log=(run/'launch.log').read_text().splitlines()
    post=(run/'postflight.log').read_text().splitlines()
    gone='Both temporary labels, paths and processes absent'
    require(gone in post and 'No service processes remain' in post,'residual resources')
    require('Operation status 0 teardown status 0' in log and
            'System jobs absent and private stores empty' in log,'teardown')
    def cohort(key):
        hits=[row.split()[2:] for row in log if row.startswith(key+' cohort ')]
        require(len(hits)==1 and len(set(hits[0]))==len(hits[0])==4 and
                all(pid.isdecimal() and int(pid)>1 for pid in hits[0]),key)
        return hits[0]
    ids=cohort('Live')
    require(cohort('Stable')==ids,'changed role')
    start=log.index('Live cohort '+' '.join(ids))
    end=log.index('Stable cohort '+' '.join(ids))
    require(start<end<log.index(gone,start),'observation order')
    observations=log[start+1:end]
    roles=('broker','host','dispatch')
    absent=['Absent '+role+'.sock' for role in roles]
    if all(observations.count(item)==1 for item in absent+['Issuer state empty']):
        require(not any('Enrolled ' in line for line in log),'conflicting result')
        print('Expected 3 reciprocal consumed enrollments, observed 0 with four stable roles and empty issuer state.',file=sys.stderr)
        return 1
    require(not any(item in log for item in absent+['Issuer state empty']),'partial evidence')
    keys=set()
    for role,pid in zip(roles,ids[1:]):
        rows=[row for row in observations if row.startswith('Enrolled '+role+' ')]
        require(len(rows)==1,role)
        match=re.fullmatch(f'Enrolled {role} {pid} reciprocal consumed closed ([0-9a-f]{{64}})',rows[0])
        require(match,role+' receipt')
        keys.add(match[1])
    require(len(keys)==3,'key reuse')
    for check in ('substitute','replay','expiry','retirement','fresh restart','no inheritance'):
        require(observations.count('Verified '+check)==1,check)
    print('Verified three independently observed reciprocal enrollments and retirement controls')
    return 0

if __name__=='__main__':
    try:
        sys.exit(main(Path(sys.argv[1])))
    except (OSError, ValueError, IndexError) as error:
        print("Invalid qualification run:", error, file=sys.stderr)
        sys.exit(2)
