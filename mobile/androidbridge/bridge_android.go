//go:build android

package main

/*
#include <jni.h>
#include <stdint.h>

static jstring vz_new_jstring_utf16(JNIEnv *env, const jchar *chars, jsize len) {
	if (chars == NULL || len == 0) {
		jchar empty = 0;
		return (*env)->NewString(env, &empty, 0);
	}
	return (*env)->NewString(env, chars, len);
}

static jsize vz_get_jstring_len(JNIEnv *env, jstring s) {
	if (s == NULL) {
		return 0;
	}
	return (*env)->GetStringLength(env, s);
}

static const jchar *vz_get_jstring_chars(JNIEnv *env, jstring s) {
	if (s == NULL) {
		return NULL;
	}
	return (*env)->GetStringChars(env, s, NULL);
}

static void vz_release_jstring_chars(JNIEnv *env, jstring s, const jchar *chars) {
	if (s != NULL && chars != NULL) {
		(*env)->ReleaseStringChars(env, s, chars);
	}
}
*/
import "C"

import (
	"unicode/utf16"
	"unsafe"

	"vivazipline/mobile/core"
)

func main() {}

func jstringToGo(env *C.JNIEnv, js C.jstring) string {
	n := int(C.vz_get_jstring_len(env, js))
	if n <= 0 {
		return ""
	}
	chars := C.vz_get_jstring_chars(env, js)
	if chars == nil {
		return ""
	}
	defer C.vz_release_jstring_chars(env, js, chars)
	buf := unsafe.Slice((*uint16)(unsafe.Pointer(chars)), n)
	return string(utf16.Decode(buf))
}

func goToJString(env *C.JNIEnv, s string) C.jstring {
	if s == "" {
		return C.vz_new_jstring_utf16(env, nil, 0)
	}
	u16 := utf16.Encode([]rune(s))
	if len(u16) == 0 {
		return C.vz_new_jstring_utf16(env, nil, 0)
	}
	return C.vz_new_jstring_utf16(env, (*C.jchar)(unsafe.Pointer(&u16[0])), C.jsize(len(u16)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeInit
func Java_dev_vivazipline_engine_NativeBridge_nativeInit(env *C.JNIEnv, _ C.jclass, dataDir, downloadDir C.jstring) C.jstring {
	if err := core.Init(jstringToGo(env, dataDir), jstringToGo(env, downloadDir)); err != nil {
		return goToJString(env, err.Error())
	}
	return goToJString(env, "")
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeShutdown
func Java_dev_vivazipline_engine_NativeBridge_nativeShutdown(_ *C.JNIEnv, _ C.jclass) {
	core.Shutdown()
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeSnapshotJson
func Java_dev_vivazipline_engine_NativeBridge_nativeSnapshotJson(env *C.JNIEnv, _ C.jclass) C.jstring {
	return goToJString(env, core.SnapshotJSON())
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeDetailJson
func Java_dev_vivazipline_engine_NativeBridge_nativeDetailJson(env *C.JNIEnv, _ C.jclass, id C.jstring) C.jstring {
	return goToJString(env, core.DetailJSON(jstringToGo(env, id)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeProbeJson
func Java_dev_vivazipline_engine_NativeBridge_nativeProbeJson(env *C.JNIEnv, _ C.jclass, rawURL C.jstring) C.jstring {
	return goToJString(env, core.ProbeJSON(jstringToGo(env, rawURL)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeAddDownloadJson
func Java_dev_vivazipline_engine_NativeBridge_nativeAddDownloadJson(env *C.JNIEnv, _ C.jclass, reqJSON C.jstring) C.jstring {
	return goToJString(env, core.AddDownloadJSON(jstringToGo(env, reqJSON)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeStart
func Java_dev_vivazipline_engine_NativeBridge_nativeStart(env *C.JNIEnv, _ C.jclass, id C.jstring) {
	core.Start(jstringToGo(env, id))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativePause
func Java_dev_vivazipline_engine_NativeBridge_nativePause(env *C.JNIEnv, _ C.jclass, id C.jstring) {
	core.Pause(jstringToGo(env, id))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeDelete
func Java_dev_vivazipline_engine_NativeBridge_nativeDelete(env *C.JNIEnv, _ C.jclass, id C.jstring, withFile C.jboolean) {
	core.Delete(jstringToGo(env, id), withFile != 0)
}

//export Java_dev_vivazipline_engine_NativeBridge_nativePauseAll
func Java_dev_vivazipline_engine_NativeBridge_nativePauseAll(_ *C.JNIEnv, _ C.jclass) {
	core.PauseAll()
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeResumeAll
func Java_dev_vivazipline_engine_NativeBridge_nativeResumeAll(_ *C.JNIEnv, _ C.jclass) {
	core.ResumeAll()
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeSettingsJson
func Java_dev_vivazipline_engine_NativeBridge_nativeSettingsJson(env *C.JNIEnv, _ C.jclass) C.jstring {
	return goToJString(env, core.SettingsJSON())
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeUpdateSettingsJson
func Java_dev_vivazipline_engine_NativeBridge_nativeUpdateSettingsJson(env *C.JNIEnv, _ C.jclass, reqJSON C.jstring) C.jstring {
	return goToJString(env, core.UpdateSettingsJSON(jstringToGo(env, reqJSON)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeCheckUpdateJson
func Java_dev_vivazipline_engine_NativeBridge_nativeCheckUpdateJson(env *C.JNIEnv, _ C.jclass) C.jstring {
	return goToJString(env, core.CheckUpdateJSON())
}
