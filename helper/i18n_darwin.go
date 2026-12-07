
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

var macLangJA = map[string]string{
	"mac.permissionTitle": "入力監視の許可が必要です",
	"mac.permissionMessage": "システム設定 > プライバシーとセキュリティ > 入力監視でBlockTuberを許可してください。\n\n許可した後、BlockTuberを再起動してください。",
	"mac.mouseTitle": "マウス入力エラー",
	"mac.mouseMessage": "システム設定 > プライバシーとセキュリティ > 入力監視でBlockTuberが許可されているか確認してください。",
	"mac.serverTitle": "BlockTuberを起動できません",
	"mac.settings": "設定:",
	"mac.exit": "終了: Control+C",
}

var macLangEN = map[string]string{
	"mac.permissionTitle": "Input Monitoring Permission Required",
	"mac.permissionMessage": "Allow BlockTuber in System Settings > Privacy & Security > Input Monitoring.\n\nRestart BlockTuber after granting permission.",
	"mac.mouseTitle": "Mouse Input Error",
	"mac.mouseMessage": "Make sure BlockTuber is allowed in System Settings > Privacy & Security > Input Monitoring.",
	"mac.serverTitle": "Could Not Start BlockTuber",
	"mac.settings": "Settings:",
	"mac.exit": "Exit: Control+C",
}

func macT(key string) string {
	if translated := T(key); translated != key {
		return translated
	}

	if T("_code") == "ja" {
		if translated, ok := macLangJA[key]; ok {
			return translated
		}
	}

	if translated, ok := macLangEN[key]; ok {
		return translated
	}

	return key
}
