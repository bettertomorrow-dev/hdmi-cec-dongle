#import <AppKit/AppKit.h>
#import "_cgo_export.h"

void observePower(uintptr_t handle) {
    @autoreleasepool {
        NSNotificationCenter *center = NSWorkspace.sharedWorkspace.notificationCenter;
        NSArray *names = @[NSWorkspaceWillSleepNotification, NSWorkspaceDidWakeNotification,
                           NSWorkspaceWillPowerOffNotification];
        NSMutableArray *tokens = [NSMutableArray array];
        for (NSUInteger i = 0; i < names.count; i++) {
            int event = (int)i + 2;
            id token = [center addObserverForName:names[i] object:nil
                queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
                    powerEvent(handle, event);
                }];
            [tokens addObject:token];
        }
        powerEvent(handle, 1);
        while (powerEvent(handle, 0)) {
            @autoreleasepool {
                [NSRunLoop.currentRunLoop runUntilDate:[NSDate dateWithTimeIntervalSinceNow:0.5]];
            }
        }
        for (id token in tokens) [center removeObserver:token];
    }
}
