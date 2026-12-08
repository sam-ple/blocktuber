
//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation

#include <ApplicationServices/ApplicationServices.h>
#include <pthread.h>
#include <stdint.h>

static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static int64_t dx, dy;
static CFMachPortRef tap;
extern void macCountClicks(uint16_t flags);

static CGEventRef callback(
    CGEventTapProxy proxy,
    CGEventType type,
    CGEventRef event,
    void *info
) {
    if (type == kCGEventTapDisabledByTimeout ||
        type == kCGEventTapDisabledByUserInput) {
        if (tap) {
            CGEventTapEnable(tap, true);
        }
        return event;
    }

    switch (type) {
        case kCGEventLeftMouseDown:
            macCountClicks(0x0001);
            return event;

        case kCGEventLeftMouseUp:
            macCountClicks(0x0002);
            return event;

        case kCGEventRightMouseDown:
            macCountClicks(0x0004);
            return event;

        case kCGEventRightMouseUp:
            macCountClicks(0x0008);
            return event;

        default:
            break;
    }

    pthread_mutex_lock(&lock);

    dx += CGEventGetIntegerValueField(
        event, kCGMouseEventDeltaX
    );

    dy += CGEventGetIntegerValueField(
        event, kCGMouseEventDeltaY
    );

    pthread_mutex_unlock(&lock);

    return event;
}

static void take(int32_t *x, int32_t *y) {
    pthread_mutex_lock(&lock);

    *x = (int32_t)dx;
    *y = (int32_t)dy;

    dx = 0;
    dy = 0;

    pthread_mutex_unlock(&lock);
}

static int hasInputPermission(void) {
    return CGPreflightListenEventAccess() ? 1 : 0;
}

static int requestInputPermission(void) {
    return CGRequestListenEventAccess() ? 1 : 0;
}

static int setup(void) {
    CGEventMask mask =
        CGEventMaskBit(kCGEventMouseMoved) |
        CGEventMaskBit(kCGEventLeftMouseDragged) |
        CGEventMaskBit(kCGEventRightMouseDragged) |
        CGEventMaskBit(kCGEventOtherMouseDragged) |
        CGEventMaskBit(kCGEventLeftMouseDown) |
        CGEventMaskBit(kCGEventLeftMouseUp) |
        CGEventMaskBit(kCGEventRightMouseDown) |
