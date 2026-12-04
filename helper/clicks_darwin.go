//go:build darwin && cgo

package main

/*
#include <stdint.h>
*/
import "C"

//export macCountClicks
func macCountClicks(flags C.uint16_t) {
	countClicks(uint16(flags))
}
