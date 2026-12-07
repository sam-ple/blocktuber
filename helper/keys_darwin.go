
//go:build darwin && cgo && keyboard

package main

/*
#cgo LDFLAGS: -framework ApplicationServices

#include <ApplicationServices/ApplicationServices.h>
#include <stdint.h>

static int keyDown(int key) {
    if (key < 0) {
        return 0;
    }

    return CGEventSourceKeyState(
        kCGEventSourceStateCombinedSessionState,
        (CGKeyCode)key
    ) ? 1 : 0;
}

static int mouseButtonDown(int button) {
    if (button < 0) {
        return 0;
    }

    return CGEventSourceButtonState(
        kCGEventSourceStateCombinedSessionState,
        (CGMouseButton)button
    ) ? 1 : 0;
}

static uint32_t readKeys(
    int walk,
    int jump,
    int crouchKey,
    int crouchAlt
) {
    uint32_t keys = 0;

    if (walk) {
        if (keyDown(13)) keys |= 1u;
        if (keyDown(0))  keys |= 2u;
        if (keyDown(1))  keys |= 4u;
        if (keyDown(2))  keys |= 8u;
    }

    if (jump && keyDown(49)) {
        keys |= 16u;
    }

    if (keyDown(crouchKey) || keyDown(crouchAlt)) {
        keys |= 32u;
    }

    return keys;
}
*/
import "C"

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

var macKeyboard struct {
	sync.Mutex
	enabled      bool
	walk         bool
	jump         bool
	crouchKey    int
	crouchAlt    int
	crouchButton int
}

// Browser virtual key codes -> macOS key codes.
var macKeyCodes = map[int]int{
	// Letters
	65: 0,
	66: 11,
	67: 8,
	68: 2,
	69: 14,
	70: 3,
	71: 5,
	72: 4,
	73: 34,
	74: 38,
	75: 40,
	76: 37,
	77: 46,
	78: 45,
	79: 31,
	80: 35,
	81: 12,
	82: 15,
	83: 1,
	84: 17,
	85: 32,
	86: 9,
	87: 13,
	88: 7,
	89: 16,
	90: 6,

	// Number keys
	48: 29,
	49: 18,
	50: 19,
	51: 20,
	52: 21,
	53: 23,
	54: 22,
	55: 26,
	56: 28,
	57: 25,

	// Control and navigation keys
	8:  51,
	9:  48,
	13: 36,
	18: 58,
	20: 57,
	33: 116,
	34: 121,
	35: 119,
	36: 115,
	37: 123,
	38: 126,
	39: 124,
	40: 125,
	46: 117,

	// Numeric keypad
	96:  82,
	97:  83,
	98:  84,
	99:  85,
	100: 86,
	101: 87,
	102: 88,
	103: 89,
	104: 91,
	105: 92,
	106: 67,
	107: 69,
	109: 78,
	110: 65,
	111: 75,

	// Function keys
	112: 122,
	113: 120,
	114: 99,
	115: 118,
	116: 96,
	117: 97,
	118: 98,
	119: 100,
	120: 101,
	121: 109,
	122: 103,
	123: 111,
	124: 105,
	125: 107,
	126: 113,
	127: 106,
	128: 64,
	129: 79,
	130: 80,
	131: 90,

	// Punctuation (ANSI layout)
	186: 41,
	187: 24,
	188: 43,
	189: 27,
	190: 47,
	191: 44,
	192: 50,
	219: 33,
	220: 42,
	221: 30,
	222: 39,
}

func parseMacCrouchKey(value string) (int, int) {
	switch value {
	case "shift":
		return 56, 60

	case "ctrl":
		return 59, 62

	case "xb1", "xb2", "":
		return -1, -1
	}

	if !strings.HasPrefix(value, "vk") {
		return -1, -1
	}

	n, err := strconv.Atoi(value[2:])
	if err != nil {
		return -1, -1
	}

	switch n {
	case 16:
		return 56, 60

	case 17:
		return 59, 62

	case 18:
		return 58, 61

	case 27, 32, 65, 68, 83, 87, 91, 92:
		// Escape, Space, WASD and Command/Windows.
		return -1, -1
	}

	if key, ok := macKeyCodes[n]; ok {
		return key, -1
	}

	return -1, -1
}

func init() {
	keyboardBuild = true

	macKeyboard.crouchKey = -1
	macKeyboard.crouchAlt = -1
	macKeyboard.crouchButton = -1

	setKeyGroups = func(
		walk, jump bool,
		crouch string,
	) bool {
		macKeyboard.Lock()
		defer macKeyboard.Unlock()

		macKeyboard.walk = walk
		macKeyboard.jump = jump

		macKeyboard.crouchKey,
			macKeyboard.crouchAlt =
			parseMacCrouchKey(crouch)

		macKeyboard.crouchButton = -1

		switch crouch {
		case "xb1":
			macKeyboard.crouchButton = 3

		case "xb2":
			macKeyboard.crouchButton = 4
		}

		// Return whether keyboard monitoring is needed.
		// Mouse side buttons alone do not require it.
		return walk ||
			jump ||
			macKeyboard.crouchKey >= 0
	}

	setKeyboard = func(on bool) {
		macKeyboard.Lock()
		defer macKeyboard.Unlock()

		macKeyboard.enabled = on
	}

	keyFields = func() string {
		macKeyboard.Lock()
		defer macKeyboard.Unlock()

		var keys uint32

		if macKeyboard.enabled {
			var walk, jump C.int

			if macKeyboard.walk {
				walk = 1
			}

			if macKeyboard.jump {
				jump = 1
			}

			keys = uint32(C.readKeys(
				walk,
				jump,
				C.int(macKeyboard.crouchKey),
				C.int(macKeyboard.crouchAlt),
			))
		}

		// Mouse side buttons are independent of
		// keyboard monitoring.
		if macKeyboard.crouchButton >= 0 {
			if C.mouseButtonDown(
				C.int(macKeyboard.crouchButton),
			) != 0 {
				keys |= 32
			}
		}

		return fmt.Sprintf(`,"k":%d`, keys)
	}
}
