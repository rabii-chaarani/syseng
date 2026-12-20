//go:build syseng_enrollment && cgo

package main

/*
#cgo LDFLAGS: -framework CoreFoundation -framework SystemConfiguration -framework Security -lbsm
#include <CoreFoundation/CoreFoundation.h>
#include <SystemConfiguration/SystemConfiguration.h>
#include <Security/Security.h>
#include <launch.h>
#include <bsm/libbsm.h>
#include <sys/sysctl.h>
#include <sys/un.h>
#include <sys/proc.h>
#include <libproc.h>
#include <sys/socket.h>
#include <fcntl.h>
#include <unistd.h>
#include <stdlib.h>
#include <stddef.h>
#include <os/log.h>
static void evidence(const char *message) {
 os_log_t log=os_log_create("local.syseng.qualification407","enrollment");
 os_log_info(log,"%{public}s",message);
 os_release(log);
}

static int listener(const char *name) {
 int *fds=NULL;
 size_t n=0;
 if(launch_activate_socket(name,&fds,&n))return -1;
 int fd=-2;
 if(n==1 && fds && fds[0]>=3) {
   if(fcntl(fds[0],F_SETFD,FD_CLOEXEC)==0)fd=fds[0];
   else fd=-3;
 }
 if(fd<0 && fds)for(size_t i=0;i<n;i++)close(fds[i]);
 free(fds);
 return fd;
}
static int shape(int fd,const char *expected) {
 int type=0;
 socklen_t n=sizeof type;
 if(getsockopt(fd,SOL_SOCKET,SO_TYPE,&type,&n)||n!=sizeof type||type!=SOCK_STREAM)return 4;
 // Darwin rejects getsockopt(SO_ACCEPTCONN) even on a live Unix listener.
 // Read the same kernel option bit on this process-owned descriptor.
 struct socket_fdinfo info={0};
 if(proc_pidfdinfo(getpid(),fd,PROC_PIDFDSOCKETINFO,&info,sizeof info)!=sizeof info ||
    info.psi.soi_family!=AF_UNIX || !(info.psi.soi_options & SO_ACCEPTCONN))return 5;
 struct sockaddr_un a={0};
 n=sizeof a;
 if(getsockname(fd,(struct sockaddr*)&a,&n))return 6;
 if(a.sun_family!=AF_UNIX || n>sizeof a || n!=a.sun_len)return 10;
 size_t len=strlen(expected),end=offsetof(struct sockaddr_un,sun_path)+len;
 if(len>=sizeof a.sun_path || (n!=end && n!=end+1 && n!=sizeof a))return 11;
 if(memcmp(a.sun_path,expected,len))return 12;
 // launchd may pass a full sockaddr_un. Never ignore hidden tail data.
 for(size_t i=end;i<n;i++)if(((unsigned char*)&a)[i]!=0)return 13;
 return 0;
}
static uint64_t started(pid_t pid,uid_t uid) {
 int mib[]={CTL_KERN,KERN_PROC,KERN_PROC_PID,pid};
 struct kinfo_proc info={0};
 size_t n=sizeof info;
 if(sysctl(mib,4,&info,&n,NULL,0)||n!=sizeof info||
    info.kp_proc.p_pid!=pid||info.kp_proc.p_stat==SZOMB||
    info.kp_eproc.e_ppid!=1||info.kp_eproc.e_ucred.cr_uid!=uid)return 0;
 struct timeval start=info.kp_proc.p_starttime;
 return start.tv_sec*1000000ULL+start.tv_usec;
}
static int foreground(void) {
 uid_t uid=(uid_t)-1;
 CFStringRef user=SCDynamicStoreCopyConsoleUser(NULL,&uid,NULL);
 if(!user)return 0;
 CFRelease(user);
 return uid==501;
}
static int token(int fd,audit_token_t *out) {
 if(fd==-1){
   mach_msg_type_number_t count=TASK_AUDIT_TOKEN_COUNT;
   return task_info(mach_task_self(),TASK_AUDIT_TOKEN,(task_info_t)out,&count)==KERN_SUCCESS &&
          count==TASK_AUDIT_TOKEN_COUNT;
 }
 socklen_t n=sizeof *out;
 return !getsockopt(fd,SOL_LOCAL,LOCAL_PEERTOKEN,out,&n)&&n==sizeof *out;
}
static int valid_code(audit_token_t *t,const char *rule) {
 CFDataRef data=CFDataCreate(NULL,(const UInt8*)t,sizeof *t);
 CFStringRef text=CFStringCreateWithCString(NULL,rule,kCFStringEncodingUTF8);
 const void *keys[]={kSecGuestAttributeAudit,kSecGuestAttributeDynamicCode};
 const void *values[]={data,kCFBooleanTrue};
 CFDictionaryRef attrs=data?CFDictionaryCreate(NULL,keys,values,2,&kCFTypeDictionaryKeyCallBacks,&kCFTypeDictionaryValueCallBacks):NULL;
 SecCodeRef guest=NULL;
 SecRequirementRef req=NULL;
 int ok=attrs&&text&&SecCodeCopyGuestWithAttributes(NULL,attrs,0,&guest)==0&&guest&&
   SecRequirementCreateWithString(text,0,&req)==0&&req&&SecCodeCheckValidity(guest,kSecCSDefaultFlags,req)==0;
 if(req)CFRelease(req);
 if(guest)CFRelease(guest);
 if(attrs)CFRelease(attrs);
 if(text)CFRelease(text);
 if(data)CFRelease(data);
 return ok;
}
static int matches(int fd,pid_t pid,uid_t uid,unsigned asid,unsigned version,const char *rule) {
 audit_token_t t={0},after={0};
 if(!token(fd,&t)||audit_token_to_pid(t)!=pid||audit_token_to_pidversion(t)<=0||(unsigned)audit_token_to_pidversion(t)!=version||
    audit_token_to_euid(t)!=uid||audit_token_to_ruid(t)!=uid)return 0;
 if(uid==501 && (audit_token_to_asid(t)!=asid||audit_token_to_auid(t)!=501))return 0;
 return valid_code(&t,rule)&&token(fd,&after)&&!memcmp(&t,&after,sizeof t);
}
*/
import "C"

import (
	"crypto/sha256"
	"fmt"
	e "github.com/rabii-chaarani/syseng/src/Syseng/nativeSetup/enrollment"
	"os"
	"runtime"
	"unsafe"
)

func foreground() bool { return C.foreground() != 0 }

func matches(fd int, r e.Roster, role e.Role) bool {
	id := r.Roles[role]
	rule := C.CString(fmt.Sprintf("identifier \"local.syseng.%s-407\" and cdhash H\"%x\"", names[role], id.CDHash))
	defer C.free(unsafe.Pointer(rule))
	return C.matches(C.int(fd), C.pid_t(id.PID), C.uid_t(uids[role]), C.uint(r.Session), C.uint(id.Version), rule) != 0
}
func activate(role e.Role) (*os.File, int) {
	name := C.CString(names[role])
	defer C.free(unsafe.Pointer(name))
	fd := int(C.listener(name))
	if fd < 0 {
		return nil, -fd
	}
	return os.NewFile(uintptr(fd), names[role]), 0
}
func rawCheck(f *os.File, expected string) int {
	name := C.CString(expected)
	defer C.free(unsafe.Pointer(name))
	step := int(C.shape(C.int(f.Fd()), name))
	runtime.KeepAlive(f)
	return step
}

func birthTime(i int, pid uint32) uint64 { return uint64(C.started(C.pid_t(pid), C.uid_t(uids[i]))) }
func observe(r e.Roster, role e.Role, event string, o e.Observation) {
	// Whole event is public. Never include key bytes, PIDs, or caller data.
	correlation := sha256.Sum256(append([]byte("public-run-v1:"), r.Generation[:]...))
	message := C.CString(fmt.Sprintf("handoff-v1 %x %s %s %x %x %x %x %x", correlation, names[role], event, o.Controller, o.Key, o.Receipt, o.Ack, r.Digest()))
	defer C.free(unsafe.Pointer(message))
	C.evidence(message)
}
