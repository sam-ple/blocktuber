
//go:build darwin && cgo && keyboard

package main

/*
#cgo LDFLAGS: -framework ApplicationServices

#include <ApplicationServices/ApplicationServices.h>
#include <stdint.h>

static int keyDown(CGKeyCode key) {
    return CGEventSourceKeyState(
        kCGEventSourceStateCombinedSessionState,
        key
    ) ? 1 : 0;
}

static uint32_t readKeys(
    int walk,
    int jump,
    int crouch
) {
    uint32_t keys = 0;

    // WASD
    if (walk) {
        if (keyDown(13)) keys |= 1u;
        if (keyDown(0))  keys |= 2u;
        if (keyDown(1))  keys |= 4u;
        if (keyDown(2))  keys |= 8u;
    }

    // Space
    if (jump && keyDown(49)) {
        keys |= 16u;
    }

    // Shift
    if (crouch == 1) {
        if (keyDown(56) || keyDown(60)) {
            keys |= 32u;
        }
    }

    // Control
    if (crouch == 2) {
        if (keyDown(59) || keyDown(62)) {
            keys |= 32u;
        }
    }

    return keys;
}
*/
import "C"

import (
	"fmt"
	"sync"
)

var macKeyboard struct {
	sync.Mutex
	enabled bool
	walk    bool
	jump    bool
	crouch  int
}

func init() {
	keyboardBuild = true

	setKeyGroups = func(walk, jump bool, crouch string) {
		macKeyboard.Lock()
		defer macKeyboard.Unlock()

		macKeyboard.walk = walk
		macKeyboard.jump = jump

		switch crouch {
		case "shift":
			macKeyboard.crouch = 1
		case "ctrl":
			macKeyboard.crouch = 2
		default:
			macKeyboard.crouch = 0
		}
	}

	setKeyboard = func(on bool) {
		macKeyboard.Lock()
		defer macKeyboard.Unlock()

		macKeyboard.enabled = on
	}

	keyFields = func() string {
		macKeyboard.Lock()
		defer macKeyboard.Unlock()

		if !macKeyboard.enabled {
			return `,"k":0`
		}

		var walk, jump C.int

		if macKeyboard.walk {
			walk = 1
		}

		if macKeyboard.jump {
			jump = 1
		}

		keys := C.readKeys(
			walk,
			jump,
			C.int(macKeyboard.crouch),
		)

		return fmt.Sprintf(`,"k":%d`, uint32(keys))
	}
}
