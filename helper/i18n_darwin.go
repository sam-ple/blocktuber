
//go:build darwin && cgo

package main

/*
#cgo LDFLAGS: -framework CoreFoundation

#include <CoreFoundation/CoreFoundation.h>

static int macPreferredLanguage(char *buffer, int size) {
    CFArrayRef languages = CFLocaleCopyPreferredLanguages();

    if (!languages) {
        return 0;
    }

    int result = 0;

    if (CFArrayGetCount(languages) > 0) {
        CFStringRef language =
            (CFStringRef)CFArrayGetValueAtIndex(languages, 0);

        result = CFStringGetCString(
            language,
            buffer,
            size,
            kCFStringEncodingUTF8
        ) ? 1 : 0;
    }

    CFRelease(languages);

    return result;
}
*/
import "C"

func init() {
	osLangCode = func() string {
		var buffer [256]C.char

		if C.macPreferredLanguage(
			&buffer[0],
			C.int(len(buffer)),
		) == 0 {
			return ""
		}

		return C.GoString(&buffer[0])
	}
}
