
//go:build darwin && cgo

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>

@interface BlockTuberWindow : NSWindow
@end

@implementation BlockTuberWindow

- (void)noResponderFor:(SEL)eventSelector {
    if (eventSelector == @selector(keyDown:)) {
        return;
    }

    [super noResponderFor:eventSelector];
}

@end

@interface BlockTuberDelegate : NSObject <NSApplicationDelegate>
@end

@implementation BlockTuberDelegate

- (BOOL)applicationShouldHandleReopen:
    (NSApplication *)sender
    hasVisibleWindows:(BOOL)flag {

    for (NSWindow *window in [sender windows]) {
        if ([window isMiniaturized]) {
            [window deminiaturize:nil];
        }

        if ([[window contentView] isKindOfClass:
            [WKWebView class]]) {
            [window makeKeyAndOrderFront:nil];
            break;
        }
    }

    [sender activateIgnoringOtherApps:YES];

    return NO;
}

- (BOOL)applicationShouldTerminateAfterLastWindowClosed:
    (NSApplication *)sender {
    return YES;
}

- (NSApplicationTerminateReply)applicationShouldTerminate:
    (NSApplication *)sender {

    [NSApp stop:nil];

    NSEvent *event = [NSEvent
        otherEventWithType:NSEventTypeApplicationDefined
        location:NSZeroPoint
        modifierFlags:0
        timestamp:0
        windowNumber:0
        context:nil
        subtype:0
        data1:0
        data2:0
    ];

    [NSApp postEvent:event atStart:YES];

    return NSTerminateCancel;
}

@end

void showAlert(const char *title, const char *message) {
    @autoreleasepool {
        NSApplication *app =
            [NSApplication sharedApplication];

        [app setActivationPolicy:
            NSApplicationActivationPolicyRegular];

        [app activateIgnoringOtherApps:YES];

        NSAlert *alert = [[NSAlert alloc] init];

        [alert setAlertStyle:NSAlertStyleWarning];

        [alert setMessageText:
            [NSString stringWithUTF8String:title]];

        [alert setInformativeText:
            [NSString stringWithUTF8String:message]];

        [alert addButtonWithTitle:@"OK"];

        [alert runModal];
    }
}

void runWebView(const char *url) {
    @autoreleasepool {
        NSApplication *app =
            [NSApplication sharedApplication];

        [app setActivationPolicy:
            NSApplicationActivationPolicyRegular];

        BlockTuberDelegate *delegate =
            [[BlockTuberDelegate alloc] init];

        [app setDelegate:delegate];

        NSRect frame = NSMakeRect(0, 0, 1100, 800);

        NSWindow *window = [[BlockTuberWindow alloc]
            initWithContentRect:frame
            styleMask:
                NSWindowStyleMaskTitled |
                NSWindowStyleMaskClosable |
                NSWindowStyleMaskMiniaturizable |
                NSWindowStyleMaskResizable
            backing:NSBackingStoreBuffered
            defer:NO
        ];

        [window setTitle:@"BlockTuber"];
        [window setReleasedWhenClosed:NO];
        [window setMinSize:NSMakeSize(640, 480)];

        WKWebViewConfiguration *config =
            [[WKWebViewConfiguration alloc] init];

        WKWebView *webView = [[WKWebView alloc]
            initWithFrame:frame
            configuration:config
        ];

        [webView setAutoresizingMask:
            NSViewWidthSizable |
            NSViewHeightSizable
        ];

        [window setContentView:webView];

        NSString *address =
            [NSString stringWithUTF8String:url];

        NSURL *target =
            [NSURL URLWithString:address];

        if (target) {
            [webView loadRequest:
                [NSURLRequest requestWithURL:target]
            ];
        }

        [window center];
        [window makeKeyAndOrderFront:nil];

        [app finishLaunching];
        [app activateIgnoringOtherApps:YES];

        [app run];

        [app setDelegate:nil];
    }
}
