//go:build cgo

#import <Foundation/Foundation.h>
#import <Security/Security.h>
#import <sys/proc.h>
#import <libproc.h>
#import <xpc/xpc.h>
#import "mach.h"

// All connection state is confined to this lane's serial queue. Copied
// handler blocks retain the lane until XPC delivers its final event.
@interface SysengMachLane : NSObject {
@public
    dispatch_queue_t queue;
    dispatch_semaphore_t ready;
    xpc_connection_t listener, peer;
    SecRequirementRef requirement;
    NSData *pending;
    pid_t pid;
    uid_t uid;
    uint64_t stamp;
    BOOL dead;
}
- (void)stop;
- (BOOL)live;
- (void)receive:(xpc_object_t)message;
- (void)attach:(xpc_connection_t)connection requirement:(NSString *)rule;
@end

#ifdef SYSENG_ROLE_IDENTITY
#import <sys/sysctl.h>

// PROC_PIDTBSDINFO refuses other service accounts. Use the same kernel
// start time for the installed role check and every subsequent XPC check.
uint64_t pilot_started(pid_t pid, uid_t uid, gid_t *gid) {
    int mib[] = {CTL_KERN, KERN_PROC, KERN_PROC_PID, pid};
    struct kinfo_proc info = {0};
    size_t n = sizeof info;
    if (sysctl(mib, 4, &info, &n, NULL, 0) || n != sizeof info ||
        info.kp_proc.p_pid != pid || info.kp_proc.p_stat == SZOMB ||
        info.kp_eproc.e_ucred.cr_uid != uid || info.kp_eproc.e_ucred.cr_ngroups < 1) return 0;
    if (gid) *gid = info.kp_eproc.e_ucred.cr_groups[0];
    struct timeval start = info.kp_proc.p_starttime;
    return start.tv_sec * 1000000ULL + start.tv_usec;
}
#endif
#if defined(SYSENG_PILOT) || defined(SYSENG_ROLE_IDENTITY)
static uint64_t started(pid_t pid, uid_t uid) { return pilot_started(pid,uid,NULL); }
#else
static uint64_t started(pid_t pid, uid_t uid) {
    struct proc_bsdinfo info = {0};
    if (proc_pidinfo(pid, PROC_PIDTBSDINFO, 0, &info, sizeof info) != sizeof info ||
        info.pbi_uid != uid || info.pbi_status == SZOMB) return 0;
    return info.pbi_start_tvsec * 1000000ULL + info.pbi_start_tvusec;
}
#endif

@implementation SysengMachLane
- (void)dealloc {
    if (requirement) CFRelease(requirement);
    dispatch_release(queue);
    dispatch_release(ready);
    [super dealloc];
}
- (void)stop {
    if (dead) return;
    dead = YES;
    [pending release];
    pending = nil;
    if (listener) { xpc_connection_cancel(listener); xpc_release(listener); listener = NULL; }
    if (peer) { xpc_connection_cancel(peer); xpc_release(peer); peer = NULL; }
    dispatch_semaphore_signal(ready);
}
- (BOOL)live {
    return !dead && peer && stamp && stamp == started(pid,uid) &&
        xpc_connection_get_pid(peer) == pid && xpc_connection_get_euid(peer) == uid;
}
- (void)receive:(xpc_object_t)m {
    if (pending || xpc_get_type(m) != XPC_TYPE_DICTIONARY || ![self live] ||
        xpc_dictionary_get_remote_connection(m) != peer) return [self stop];
    SecCodeRef code = NULL;
    if (SecCodeCreateWithXPCMessage(m, kSecCSDefaultFlags, &code) != errSecSuccess)
        return [self stop];
    OSStatus status = SecCodeCheckValidity(code, kSecCSDefaultFlags, requirement);
    CFRelease(code);
    size_t size = 0;
    const void *bytes = xpc_dictionary_get_data(m,"packet",&size);
    if (status || !bytes || !size || size > INT_MAX || xpc_dictionary_get_count(m) != 1)
        return [self stop];
    pending = [[NSData alloc] initWithBytes:bytes length:size];
    dispatch_semaphore_signal(ready);
}
- (void)attach:(xpc_connection_t)c requirement:(NSString *)rule {
    if (dead || peer || xpc_connection_set_peer_code_signing_requirement(c, rule.UTF8String)) {
        xpc_connection_cancel(c);
        return [self stop];
    }
    peer = xpc_retain(c);
    xpc_connection_set_target_queue(c,queue);
    xpc_connection_set_event_handler(c, ^(xpc_object_t m){ [self receive:m]; });
    xpc_connection_activate(c);
}
@end

mach_lane lane_open(const char *name,const char *rule,int pid,int uid,int server) {
    @autoreleasepool {
        SysengMachLane *s = [SysengMachLane new];
        s->queue = dispatch_queue_create(name,DISPATCH_QUEUE_SERIAL);
        s->ready = dispatch_semaphore_create(0);
        s->pid = pid; s->uid = uid; s->stamp = started(pid,uid);
        NSString *req = [NSString stringWithUTF8String:rule];
        if (!s->stamp || SecRequirementCreateWithString((CFStringRef)req,0,&s->requirement)) {
            [s release]; return NULL;
        }
        xpc_connection_t c = xpc_connection_create_mach_service(name,s->queue,
            server ? XPC_CONNECTION_MACH_SERVICE_LISTENER : 0);
        if (!c) { [s release]; return NULL; }
        if (!server) {
            [s attach:c requirement:req];
            xpc_release(c);
        } else {
            s->listener = c;
            if (xpc_connection_set_peer_code_signing_requirement(c,rule)) {
                [s stop]; [s release]; return NULL;
            }
            xpc_connection_set_event_handler(c, ^(xpc_object_t event){
                if (xpc_get_type(event) != XPC_TYPE_CONNECTION) return [s stop];
                [s attach:event requirement:req];
            });
            xpc_connection_activate(c);
        }
        return s;
    }
}
uint64_t lane_stamp(mach_lane ptr) { return ((SysengMachLane *)ptr)->stamp; }
int lane_live(mach_lane ptr) {
    SysengMachLane *s = ptr;
    __block BOOL ok;
    dispatch_sync(s->queue, ^{ ok = [s live]; });
    return ok;
}
int lane_send(mach_lane ptr,const void *bytes,size_t length) {
    SysengMachLane *s = ptr;
    __block BOOL ok = NO;
    dispatch_sync(s->queue, ^{
        // Only the connecting role's fixed hello precedes the first receive.
        if (s->dead || !s->peer || s->stamp != started(s->pid,s->uid)) return;
        xpc_object_t m = xpc_dictionary_create(NULL,NULL,0);
        xpc_dictionary_set_data(m,"packet",bytes,length);
        xpc_connection_send_message(s->peer,m);
        xpc_release(m);
        ok = YES;
    });
    return ok;
}
int lane_read(mach_lane ptr,void **out) {
    SysengMachLane *s = ptr;
    if (dispatch_semaphore_wait(s->ready,dispatch_time(DISPATCH_TIME_NOW,50*NSEC_PER_MSEC))) return 0;
    __block int n = -1;
    dispatch_sync(s->queue, ^{
        if (![s live] || !s->pending) return;
        *out = malloc(s->pending.length);
        if (!*out) return;
        n = (int)s->pending.length;
        memcpy(*out,s->pending.bytes,n);
        [s->pending release]; s->pending = nil;
    });
    return n;
}
void lane_close(mach_lane ptr) {
    SysengMachLane *s = ptr;
    dispatch_sync(s->queue, ^{ [s stop]; });
    [s release];
}

int lane_image(void *out) {
    SecCodeRef code = NULL;
    CFDictionaryRef info = NULL;
    if (SecCodeCopySelf(0,&code)) return 0;
    OSStatus status = SecCodeCopySigningInformation(code,0,&info);
    CFRelease(code);
    if (status) return 0;
    CFDataRef hash = CFDictionaryGetValue(info,kSecCodeInfoUnique);
    int ok = hash && CFDataGetLength(hash) == 20;
    if (ok) memcpy(out,CFDataGetBytePtr(hash),20);
    CFRelease(info);
    return ok;
}
