//go:build darwin && arm64 && cgo

#import <AppKit/AppKit.h>
#import <CoreGraphics/CGSession.h>
#import <LocalAuthentication/LocalAuthentication.h>
#import <Security/Security.h>
#import <sys/socket.h>
#import <sys/un.h>
#import <errno.h>
#import <string.h>
#import <unistd.h>

static BOOL standaloneSigningInfo(SecStaticCodeRef code, CFDataRef *unique) {
    if (!code || SecStaticCodeCheckValidity(code,kSecCSStrictValidate | kSecCSCheckAllArchitectures,NULL)!=errSecSuccess) return NO;
    CFDictionaryRef info=NULL;
    if (SecCodeCopySigningInformation(code,kSecCSSigningInformation,&info)!=errSecSuccess || !info) return NO;
    CFStringRef identifier=(CFStringRef)CFDictionaryGetValue(info,kSecCodeInfoIdentifier);
    CFDataRef cdhash=(CFDataRef)CFDictionaryGetValue(info,kSecCodeInfoUnique);
    CFNumberRef number=(CFNumberRef)CFDictionaryGetValue(info,kSecCodeInfoFlags);
    int32_t flags=0;
    BOOL valid=identifier && CFEqual(identifier,CFSTR("local.syseng.uc01.design")) && cdhash && number &&
        CFNumberGetValue(number,kCFNumberSInt32Type,&flags) && (flags&kSecCodeSignatureRuntime);
    if (valid && unique) *unique=(CFDataRef)CFRetain(cdhash);
    CFRelease(info);
    return valid;
}

static BOOL standaloneLiveCodeInfo(SecCodeRef code, CFDataRef *unique) {
    if (!code || SecCodeCheckValidity(code,kSecCSStrictValidate,NULL)!=errSecSuccess) return NO;
    SecStaticCodeRef staticCode=NULL;
    if (SecCodeCopyStaticCode(code,kSecCSDefaultFlags,&staticCode)!=errSecSuccess || !staticCode) return NO;
    BOOL valid=standaloneSigningInfo(staticCode,unique);
    CFRelease(staticCode);
    return valid;
}

static SecStaticCodeRef standaloneStaticCode(const char *path) {
    if (!path) return NULL;
    CFURLRef url=CFURLCreateFromFileSystemRepresentation(kCFAllocatorDefault,(const UInt8 *)path,(CFIndex)strlen(path),false);
    if (!url) return NULL;
    SecStaticCodeRef code=NULL;
    OSStatus status=SecStaticCodeCreateWithPath(url,kSecCSDefaultFlags,&code);
    CFRelease(url);
    return status==errSecSuccess ? code : NULL;
}

int standalone_signed_self(void) {
    SecCodeRef code=NULL;
    if (SecCodeCopySelf(kSecCSDefaultFlags,&code)!=errSecSuccess) return 0;
    BOOL valid=standaloneLiveCodeInfo(code,NULL);
    CFRelease(code);
    return valid ? 1 : 0;
}

int standalone_signed_path(const char *path) {
    SecStaticCodeRef code=standaloneStaticCode(path);
    if (!code) return 0;
    BOOL valid=standaloneSigningInfo(code,NULL);
    CFRelease(code);
    return valid ? 1 : 0;
}

int standalone_signed_pid(int pid, const char *path) {
    if (pid<=1 || !path) return 0;
    CFNumberRef process=CFNumberCreate(kCFAllocatorDefault,kCFNumberIntType,&pid);
    if (!process) return 0;
    const void *keys[]={kSecGuestAttributePid};
    const void *values[]={process};
    CFDictionaryRef attributes=CFDictionaryCreate(kCFAllocatorDefault,keys,values,1,&kCFTypeDictionaryKeyCallBacks,&kCFTypeDictionaryValueCallBacks);
    CFRelease(process);
    if (!attributes) return 0;
    SecCodeRef code=NULL;
    OSStatus status=SecCodeCopyGuestWithAttributes(NULL,attributes,kSecCSDefaultFlags,&code);
    CFRelease(attributes);
    if (status!=errSecSuccess || !code) return 0;
    CFDataRef liveUnique=NULL;
    BOOL valid=standaloneLiveCodeInfo(code,&liveUnique);
    CFRelease(code);
    SecStaticCodeRef staticCode=standaloneStaticCode(path);
    CFDataRef staticUnique=NULL;
    valid=valid && staticCode && standaloneSigningInfo(staticCode,&staticUnique) && CFEqual(liveUnique,staticUnique);
    if (staticCode) CFRelease(staticCode);
    if (liveUnique) CFRelease(liveUnique);
    if (staticUnique) CFRelease(staticUnique);
    return valid ? 1 : 0;
}

int standalone_console_session(void) {
    CFDictionaryRef session=CGSessionCopyCurrentDictionary();
    if (!session) return 0;
    CFNumberRef user=(CFNumberRef)CFDictionaryGetValue(session,kCGSessionUserIDKey);
    CFBooleanRef onConsole=(CFBooleanRef)CFDictionaryGetValue(session,kCGSessionOnConsoleKey);
    CFBooleanRef loginDone=(CFBooleanRef)CFDictionaryGetValue(session,kCGSessionLoginDoneKey);
    int32_t userID=-1;
    BOOL valid=user && CFNumberGetValue(user,kCFNumberSInt32Type,&userID) && userID==(int32_t)geteuid() &&
        onConsole && CFBooleanGetValue(onConsole) && loginDone && CFBooleanGetValue(loginDone);
    CFRelease(session);
    return valid ? 1 : 0;
}

int standalone_peer_pid(int fd) {
    pid_t pid=-1;
    socklen_t length=(socklen_t)sizeof(pid);
    if (getsockopt(fd,SOL_LOCAL,LOCAL_PEERPID,&pid,&length)!=0 || length!=sizeof(pid) || pid<=1) return -1;
    return (int)pid;
}

int standalone_connection_open(int fd) {
    unsigned char byte=0;
    ssize_t count=recv(fd,&byte,1,MSG_PEEK|MSG_DONTWAIT);
    if (count>=0) return 0;
    return errno==EAGAIN || errno==EWOULDBLOCK ? 1 : 0;
}

static NSScrollView *standaloneReviewText(NSString *presentation) {
    NSScrollView *scroll=[[NSScrollView alloc] initWithFrame:NSMakeRect(0,0,760,460)];
    scroll.hasVerticalScroller=YES;
    scroll.autohidesScrollers=NO;
    scroll.borderType=NSBezelBorder;
    NSTextView *text=[[NSTextView alloc] initWithFrame:NSMakeRect(0,0,740,460)];
    text.editable=NO;
    text.selectable=YES;
    text.richText=NO;
    text.usesFindPanel=YES;
    text.font=[NSFont monospacedSystemFontOfSize:12 weight:NSFontWeightRegular];
    text.textContainerInset=NSMakeSize(8,8);
    text.string=presentation;
    text.minSize=NSMakeSize(0,460);
    text.maxSize=NSMakeSize(CGFLOAT_MAX,CGFLOAT_MAX);
    text.verticallyResizable=YES;
    text.horizontallyResizable=NO;
    text.textContainer.widthTracksTextView=YES;
    text.textContainer.containerSize=NSMakeSize(0,CGFLOAT_MAX);
    scroll.documentView=text;
    return scroll;
}

static BOOL standaloneConnected(int fd) {
    return standalone_connection_open(fd)==1;
}

static NSModalResponse standaloneCancelableAlert(NSAlert *alert, int fd) {
    NSWindow *window=alert.window;
    id monitor=[NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskKeyDown handler:^NSEvent *(NSEvent *event) {
        if (event.window==window && (event.keyCode==36 || event.keyCode==76 || event.keyCode==53)) {
            [NSApp abortModal];
            return nil;
        }
        return event;
    }];
    id observer=[NSNotificationCenter.defaultCenter addObserverForName:NSWindowWillCloseNotification object:window queue:nil usingBlock:^(NSNotification *note) {
        [NSApp abortModal];
    }];
    NSTimer *timer=[NSTimer timerWithTimeInterval:0.1 repeats:YES block:^(NSTimer *tick) {
        if (!standaloneConnected(fd)) [NSApp abortModal];
    }];
    [NSRunLoop.mainRunLoop addTimer:timer forMode:NSModalPanelRunLoopMode];
    NSModalResponse response=[alert runModal];
    [timer invalidate];
    [NSNotificationCenter.defaultCenter removeObserver:observer];
    [NSEvent removeMonitor:monitor];
    return response;
}

static BOOL standaloneAuthenticate(int fd, int mode) {
    LAContext *auth=[LAContext new];
    if (![auth canEvaluatePolicy:LAPolicyDeviceOwnerAuthentication error:nil] || !standaloneConnected(fd)) return NO;
    dispatch_semaphore_t done=dispatch_semaphore_create(0);
    __block BOOL accepted=NO;
    NSString *reason=mode==3 ? @"Open this enrolled project workspace." : mode==4 ? @"Save these project approval settings." : @"Authenticate your decision for this exact design review.";
    [auth evaluatePolicy:LAPolicyDeviceOwnerAuthentication localizedReason:reason reply:^(BOOL success,NSError *error) {
        accepted=success && error==nil;
        dispatch_semaphore_signal(done);
    }];
    while (standaloneConnected(fd)) {
        if (dispatch_semaphore_wait(done,dispatch_time(DISPATCH_TIME_NOW,100*NSEC_PER_MSEC))==0) {
            [auth invalidate];
            return accepted && standaloneConnected(fd);
        }
    }
    [auth invalidate];
    return NO;
}

@interface StandaloneFinalAlert : NSAlert
@property(nonatomic, strong) NSMutableArray<NSButton *> *confirmations;
@end

@implementation StandaloneFinalAlert
- (void)updateConfirmation:(id)sender {
    NSUInteger count=0;
    for (NSButton *box in self.confirmations) {
        if (box.state==NSControlStateValueOn) count++;
    }
    self.buttons[1].enabled=(count==3 && self.confirmations.count==3);
    self.informativeText=[NSString stringWithFormat:@"Review all three statements below the evidence. %lu of 3 confirmed.", (unsigned long)count];
}
@end

int standalone_review_prompt(const char *rawPresentation, int fd, int mode) {
    @autoreleasepool {
        if (!NSThread.isMainThread || !rawPresentation || !standaloneConnected(fd) || standalone_console_session()!=1) return -1;
        NSString *presentation=[[NSString alloc] initWithUTF8String:rawPresentation];
        if (!presentation.length || standalone_signed_self()!=1) return -1;
        [NSApplication sharedApplication];
        if (NSApp.activationPolicy==NSApplicationActivationPolicyProhibited && ![NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory]) return -1;
        if (NSApp.activationPolicy!=NSApplicationActivationPolicyAccessory && NSApp.activationPolicy!=NSApplicationActivationPolicyRegular) return -1;
        if (@available(macOS 14.0,*)) [NSApp activate];
        else [NSApp activateIgnoringOtherApps:NO];

        StandaloneFinalAlert *alert=[StandaloneFinalAlert new];
        alert.messageText=@"Review this exact design revision";
        alert.informativeText=@"Scroll through the complete project, stage, revision, fingerprint and source below. Approve or withhold requires LocalAuthentication.";
        NSScrollView *review=standaloneReviewText(presentation);
        alert.accessoryView=review;
        NSMutableArray<NSButton *> *checks=[NSMutableArray array];
        if (mode==3 || mode==4) {
            alert.messageText=mode==3 ? @"Open this project workspace?" : @"Save these approval settings?";
            alert.informativeText=mode==3 ? @"Your browser will show the selected project. Opening it makes no design decision." : @"This changes the project's human review points. No draft or final decision is recorded.";
        } else if (mode==1) {
            alert.messageText=@"Select and agree to these simulations";
            alert.informativeText=@"Review the assembly, inputs and expected results. Agreement authorizes these runs only.";
        } else if (mode==2) {
            alert.messageText=@"Final validation";
            alert.informativeText=@"Review the evidence and confirm all three statements to accept this assembly.";
            NSView *view=[[NSView alloc] initWithFrame:NSMakeRect(0,0,760,485)];
            review.frame=NSMakeRect(0,90,760,395);
            [view addSubview:review];
            for (NSString *label in @[@"I reviewed the architecture and interfaces against the requirements and constraints.",
                                      @"The simulations demonstrate the expected behaviour.",
                                      @"This is the simplest model that captures that behaviour."]) {
                NSButton *box=[NSButton checkboxWithTitle:label target:alert action:@selector(updateConfirmation:)];
                box.frame=NSMakeRect(0,60-26*checks.count,755,25);
                [view addSubview:box];
                [checks addObject:box];
            }
            alert.accessoryView=view;
        }
        [alert addButtonWithTitle:@"Cancel"].keyEquivalent=@"\r";
        [alert addButtonWithTitle:(mode==3 ? @"Open workspace" : mode==4 ? @"Save settings" : mode==1 ? @"Select and agree" : @"Approve")].keyEquivalent=@"";
        if (mode<3) [alert addButtonWithTitle:@"Withhold"].keyEquivalent=@"";
        if (mode==2) {
            alert.confirmations=checks;
            [alert updateConfirmation:nil];
        }
        NSModalResponse response=standaloneCancelableAlert(alert,fd);
        if (!standaloneConnected(fd)) return -1;
        if (response!=NSAlertSecondButtonReturn && response!=NSAlertThirdButtonReturn) return 0;
        if (mode==2 && response==NSAlertSecondButtonReturn) {
            for (NSButton *box in checks) if (box.state!=NSControlStateValueOn) return 0;
        }
        if (mode>=3 && response!=NSAlertSecondButtonReturn) return 0;
        if (!standaloneAuthenticate(fd,mode)) return standaloneConnected(fd) ? 3 : -1;
        if (!standaloneConnected(fd)) return -1;
        if (mode>=3) return 5;
        return response==NSAlertSecondButtonReturn ? (mode==2 ? 4 : 1) : 2;
    }
}

// Keep the single-use pairing fragment out of process arguments and logs.
int standalone_open_workspace(const char *link) {
    @autoreleasepool {
        if (!link || standalone_console_session()!=1 || standalone_signed_self()!=1) return 0;
        NSURL *url=[NSURL URLWithString:[NSString stringWithUTF8String:link]];
        if (![url.scheme isEqualToString:@"http"] || ![url.host isEqualToString:@"127.0.0.1"] || !url.port || !url.fragment.length) return 0;
        return [NSWorkspace.sharedWorkspace openURL:url] ? 1 : 0;
    }
}
