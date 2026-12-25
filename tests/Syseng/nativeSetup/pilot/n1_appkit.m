// Exercise the unbundled app on the main thread without showing a window,
// asking for authentication, opening a channel or signing anything.
#import "../../../../src/Syseng/engineerCli/n1_prompt_darwin_arm64.m"

int main(void) {
    @autoreleasepool {
        [NSApplication sharedApplication];
        NSLog(@"Initial policy %ld", (long)NSApp.activationPolicy);
        if (NSApp.activationPolicy!=NSApplicationActivationPolicyProhibited) return 2;
        if (!n1_prepare_application()) return 3;
        if (NSApp.activationPolicy != NSApplicationActivationPolicyAccessory) return 4;
        if (NSApp.windows.count) return 5;
        return 0;
    }
}
