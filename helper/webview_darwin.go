
//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#include <stdlib.h>

void runWebView(const char *url);
void showAlert(const char *title, const char *message);
*/
import "C"

import "unsafe"

func openWebView(url string) {
	cURL := C.CString(url)
	defer C.free(unsafe.Pointer(cURL))

	C.runWebView(cURL)
}

func showMacAlert(title, message string) {
	cTitle := C.CString(title)
	cMessage := C.CString(message)

	defer C.free(unsafe.Pointer(cTitle))
	defer C.free(unsafe.Pointer(cMessage))

	C.showAlert(cTitle, cMessage)
}
