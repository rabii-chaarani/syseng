//go:build syseng_codebasegraph && cgo

#import <AppKit/AppKit.h>
#import <LocalAuthentication/LocalAuthentication.h>
#include <poll.h>

static BOOL connected(int fd) {
    struct pollfd p = {.fd=fd, .events=POLLIN};
    return poll(&p, 1, 0)==0;
}

static NSScrollView *changeView(NSString *patch) {
    NSScrollView *view = [[NSScrollView alloc] initWithFrame:NSMakeRect(0,0,670,355)];
    view.hasVerticalScroller = YES;
    view.borderType = NSBezelBorder;
    NSTextView *text = [[NSTextView alloc] initWithFrame:view.contentView.bounds];
    text.editable = NO;
    text.richText = NO;
    text.textContainerInset = NSMakeSize(8,8);
    text.font = [NSFont monospacedSystemFontOfSize:12 weight:NSFontWeightRegular];
    text.string = patch;
    view.documentView = text;
    return view;
}

int n1_cancel_key(unsigned short key) {
    // Return, keypad Enter and Escape must all cancel.
    return key==36 || key==76 || key==53;
}

int n1_stage_selected(long response) {
    return response==NSAlertSecondButtonReturn;
}

int n1_review_decision(long response, int authenticated, int isConnected) {
    if (!authenticated || !isConnected) return 0;
    if (response==NSAlertSecondButtonReturn) return 1;
    if (response==NSAlertThirdButtonReturn) return 2;
    return 0;
}

int n1_review_cancelled(long response, int isConnected) {
    return isConnected && (response==NSAlertFirstButtonReturn || response==NSModalResponseAbort);
}

static NSModalResponse runCancelableAlert(NSAlert *alert, int fd) {
    NSWindow *window = alert.window;
    id monitor = [NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskKeyDown handler:^NSEvent *(NSEvent *e) {
        if (e.window==window && n1_cancel_key(e.keyCode)) {
            [NSApp abortModal];
            return nil;
        }
        return e;
    }];
    id observer = [NSNotificationCenter.defaultCenter addObserverForName:NSWindowWillCloseNotification
        object:window queue:nil usingBlock:^(NSNotification *note){ [NSApp abortModal]; }];
    NSTimer *timer = [NSTimer timerWithTimeInterval:0.1 repeats:YES block:^(NSTimer *t){
        if (!connected(fd)) [NSApp abortModal];
    }];
    [NSRunLoop.mainRunLoop addTimer:timer forMode:NSModalPanelRunLoopMode];
    NSModalResponse choice = [alert runModal];
    [timer invalidate];
    [NSNotificationCenter.defaultCenter removeObserver:observer];
    [NSEvent removeMonitor:monitor];
    return choice;
}

static BOOL requestStage(NSString *patch, int fd) {
    NSAlert *alert = [NSAlert new];
    alert.messageText = @"Allow the N1 edit in the private codebaseGraph pilot?";
    alert.informativeText = @"Only the change below can be staged. Formal Needs approval is a separate decision. Your project checkout will stay unchanged.\n\nBase 9321292cea1465f13df0dedb8ce00f8c04e05b57\n− Current text    + Proposed text";
    alert.accessoryView = changeView(patch);
    [alert addButtonWithTitle:@"Cancel"].keyEquivalent = @"\r";
    [alert addButtonWithTitle:@"Stage N1"].keyEquivalent = @"";
    NSModalResponse choice = runCancelableAlert(alert,fd);
    return n1_stage_selected(choice) && connected(fd);
}

static NSModalResponse requestReview(NSString *presentation, int fd) {
    NSAlert *alert = [NSAlert new];
    alert.messageText = @"Review the checked initial Needs offer";
    alert.informativeText = @"Choose an explicit decision after reviewing the exact offer and pinned N1 patch below.";
    alert.accessoryView = changeView(presentation);
    [alert addButtonWithTitle:@"Cancel"].keyEquivalent = @"\r";
    [alert addButtonWithTitle:@"Approve Needs"].keyEquivalent = @"";
    [alert addButtonWithTitle:@"Withhold"].keyEquivalent = @"";
    return runCancelableAlert(alert,fd);
}

static BOOL authenticateForReason(int fd, NSString *reason) {
    LAContext *auth = [LAContext new];
    if (![auth canEvaluatePolicy:LAPolicyDeviceOwnerAuthentication error:nil] || !connected(fd)) return NO;
    dispatch_semaphore_t done = dispatch_semaphore_create(0);
    __block BOOL accepted = NO;
    [auth evaluatePolicy:LAPolicyDeviceOwnerAuthentication
        localizedReason:reason
        reply:^(BOOL success,NSError *error) {
            accepted = success && error==nil;
            dispatch_semaphore_signal(done);
        }];
    while (connected(fd)) {
        if (dispatch_semaphore_wait(done,dispatch_time(DISPATCH_TIME_NOW,100*NSEC_PER_MSEC))==0) {
            [auth invalidate];
            return accepted && connected(fd);
        }
    }
    [auth invalidate];
    return NO;
}

static BOOL authenticate(int fd) {
    return authenticateForReason(fd,@"Allow only the reviewed codebaseGraph N1 edit to be staged.");
}

static BOOL n1_prepare_application(void) {
    if (!NSThread.isMainThread) return NO;
    [NSApplication sharedApplication];
    if (NSApp.activationPolicy==NSApplicationActivationPolicyProhibited &&
        ![NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory]) return NO;
    return NSApp.activationPolicy==NSApplicationActivationPolicyAccessory ||
           NSApp.activationPolicy==NSApplicationActivationPolicyRegular;
}

int n1_prompt(const char *patch, int cancel_fd) {
    @autoreleasepool {
        if (!NSThread.isMainThread || !patch || !connected(cancel_fd)) return 0;
        NSString *text = [NSString stringWithUTF8String:patch];
        if (!text.length || !n1_prepare_application() || !connected(cancel_fd)) return 0;
        if (@available(macOS 14.0, *)) [NSApp activate];
        else [NSApp activateIgnoringOtherApps:NO];
        return requestStage(text,cancel_fd) && authenticate(cancel_fd);
    }
}

int n1_review_prompt(const char *presentation, int cancel_fd) {
    @autoreleasepool {
        if (!NSThread.isMainThread || !presentation || !connected(cancel_fd)) return 0;
        NSString *text = [NSString stringWithUTF8String:presentation];
        if (!text.length || !n1_prepare_application() || !connected(cancel_fd)) return 0;
        if (@available(macOS 14.0, *)) [NSApp activate];
        else [NSApp activateIgnoringOtherApps:NO];
        NSModalResponse response = requestReview(text,cancel_fd);
        if (!connected(cancel_fd)) return 0;
        if (n1_review_cancelled(response,1)) return 3;
        if (response!=NSAlertSecondButtonReturn && response!=NSAlertThirdButtonReturn) return 0;
        BOOL authenticated = authenticateForReason(cancel_fd,@"Submit an authenticated decision for the checked Needs offer.");
        if (!connected(cancel_fd)) return 0;
        if (!authenticated) return 3;
        return n1_review_decision(response,authenticated,connected(cancel_fd));
    }
}

int n1_review_receipt_prompt(const char *presentation, int cancel_fd) {
    @autoreleasepool {
        if (!NSThread.isMainThread || !presentation || !connected(cancel_fd)) return 0;
        NSString *text = [NSString stringWithUTF8String:presentation];
        if (!text.length || !n1_prepare_application() || !connected(cancel_fd)) return 0;
        if (@available(macOS 14.0, *)) [NSApp activate];
        else [NSApp activateIgnoringOtherApps:NO];
        NSAlert *alert = [NSAlert new];
        alert.messageText = @"Needs review result";
        alert.informativeText = @"The returned review result is shown below.";
        alert.accessoryView = changeView(text);
        [alert addButtonWithTitle:@"Close"].keyEquivalent = @"\r";
        (void)runCancelableAlert(alert,cancel_fd);
        return connected(cancel_fd) ? 1 : 0;
    }
}
