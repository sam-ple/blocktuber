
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
        CGEventMaskBit(kCGEventRightMouseUp);

    tap = CGEventTapCreate(
        kCGSessionEventTap,
        kCGHeadInsertEventTap,
        kCGEventTapOptionListenOnly,
        mask,
        callback,
        NULL
    );

    if (!tap) {
        return 0;
    }

    CFRunLoopSourceRef source =
        CFMachPortCreateRunLoopSource(
            kCFAllocatorDefault,
            tap,
            0
        );

    if (!source) {
        CFRelease(tap);
        tap = NULL;
        return 0;
    }

    CFRunLoopAddSource(
        CFRunLoopGetCurrent(),
        source,
        kCFRunLoopCommonModes
    );

    CFRelease(source);

    CGEventTapEnable(tap, true);

    return 1;
}

// Recover mouse button releases that may have been missed.
static uint32_t checkMouseButtons(uint32_t mask) {
    if ((mask & 1) &&
        !CGEventSourceButtonState(
            kCGEventSourceStateCombinedSessionState,
            kCGMouseButtonLeft
        )) {
        mask &= ~1u;
    }

    if ((mask & 2) &&
        !CGEventSourceButtonState(
            kCGEventSourceStateCombinedSessionState,
            kCGMouseButtonRight
        )) {
        mask &= ~2u;
    }

    return mask;
}

// Detect whether the mouse cursor is currently visible.
// Apple has deprecated this API without a replacement.
static int cursorVisible(void) {
    return CGCursorIsVisible() ? 1 : 0;
}

static void position(double *x, double *y) {
    *x = *y = 0.5;

    CGEventRef event = CGEventCreate(NULL);

    if (!event) {
        return;
    }

    CGPoint p = CGEventGetLocation(event);
    CFRelease(event);

    CGRect bounds =
        CGDisplayBounds(CGMainDisplayID());

    if (bounds.size.width > 0 &&
        bounds.size.height > 0) {

        *x = (p.x - bounds.origin.x)
            / bounds.size.width;

        *y = (p.y - bounds.origin.y)
            / bounds.size.height;
    }
}
*/
import "C"

import (
	"flag"
	"fmt"
	"math"
	"os"
	"os/signal"
	"runtime"
	"syscall"
)

type macInput struct {
	cursorMode bool
}

func (m *macInput) takeDelta() (int32, int32) {
	var x, y C.int32_t

	C.take(&x, &y)

	return int32(x), int32(y)
}

func (m *macInput) cursor() (bool, float64, float64) {
	if !m.cursorMode && C.cursorVisible() == 0 {
		return false, 0.5, 0.5
	}

	var x, y C.double

	C.position(&x, &y)

	return true,
		math.Max(0, math.Min(1, float64(x))),
		math.Max(0, math.Min(1, float64(y)))
}

func init() {
	stillHeld = func(mask uint32) uint32 {
		return uint32(
			C.checkMouseButtons(C.uint32_t(mask)),
		)
	}
}

func main() {
	runtime.LockOSThread()

	initLang()

	cursor := flag.Bool(
		"cursor",
		false,
		"Force cursor position tracking",
	)

	noOpen := flag.Bool(
		"no-open",
		false,
		"Do not open settings window",
	)

	flag.Parse()

	if C.hasInputPermission() == 0 {
		fmt.Println("Input Monitoring permission is required.")

		C.requestInputPermission()

		if C.hasInputPermission() == 0 {
			message := "システム設定 > プライバシーとセキュリティ > 入力監視でBlockTuberを許可してください。\n\n許可した後、BlockTuberを再起動してください。"

			fmt.Fprintln(os.Stderr, message)

			if !*noOpen {
				showMacAlert(
					"入力監視の許可が必要です",
					message,
				)
			}

			os.Exit(1)
		}
	}

	if C.setup() == 0 {
		message := "マウス入力を開始できませんでした。\n\nシステム設定 > プライバシーとセキュリティ > 入力監視でBlockTuberが許可されているか確認してください。"

		fmt.Fprintln(os.Stderr, message)

		if !*noOpen {
			showMacAlert(
				"マウス入力エラー",
				message,
			)
		}

		os.Exit(1)
	}

	s := newStore()
	h := newHub(s)

	if err := startServer(h); err != nil {
		message := "BlockTuberのサーバーを起動できませんでした。\n\nすでにBlockTuberが起動しているか、ポート39391が使用されている可能性があります。\n\n" + err.Error()

		fmt.Fprintln(os.Stderr, message)

		if !*noOpen {
			showMacAlert(
				"BlockTuberを起動できません",
				message,
			)
		}

		os.Exit(1)
	}

	fmt.Println("BlockTuber for macOS")
	fmt.Println("設定:", baseURL)
	fmt.Println("OBS:", baseURL+"/view")
	fmt.Println("終了: Control+C")

	sig := make(chan os.Signal, 1)

	signal.Notify(
		sig,
		os.Interrupt,
		syscall.SIGTERM,
	)

	go func() {
		<-sig
		s.flush()
		os.Exit(0)
	}()

	go pump(h, &macInput{
		cursorMode: *cursor,
	})

	if *noOpen {
		C.CFRunLoopRun()
	} else {
		openWebView(baseURL)
	}

	s.flush()
}
