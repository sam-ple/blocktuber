
//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#include <stdlib.h>

void runWebView(const char *url);
*/
import "C"

import "unsafe"

func openWebView(url string) {
	cURL := C.CString(url)
	defer C.free(unsafe.Pointer(cURL))

	C.runWebView(cURL)
}
