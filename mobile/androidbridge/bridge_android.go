//go:build android

package main

/*
#include <jni.h>

extern jstring vz_new_jstring_utf16(JNIEnv *env, const jchar *chars, jsize len);
extern jsize vz_get_jstring_len(JNIEnv *env, jstring s);
extern const jchar *vz_get_jstring_chars(JNIEnv *env, jstring s);
extern void vz_release_jstring_chars(JNIEnv *env, jstring s, const jchar *chars);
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
func Java_dev_vivazipline_engine_NativeBridge_nativeInit(env *C.JNIEnv, cls C.jclass, dataDir, downloadDir C.jstring) C.jstring {
	if err := core.Init(jstringToGo(env, dataDir), jstringToGo(env, downloadDir)); err != nil {
		return goToJString(env, err.Error())
	}
	return goToJString(env, "")
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeShutdown
func Java_dev_vivazipline_engine_NativeBridge_nativeShutdown(env *C.JNIEnv, cls C.jclass) {
	core.Shutdown()
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeSnapshotJson
func Java_dev_vivazipline_engine_NativeBridge_nativeSnapshotJson(env *C.JNIEnv, cls C.jclass) C.jstring {
	return goToJString(env, core.SnapshotJSON())
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeDetailJson
func Java_dev_vivazipline_engine_NativeBridge_nativeDetailJson(env *C.JNIEnv, cls C.jclass, id C.jstring) C.jstring {
	return goToJString(env, core.DetailJSON(jstringToGo(env, id)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeProbeJson
func Java_dev_vivazipline_engine_NativeBridge_nativeProbeJson(env *C.JNIEnv, cls C.jclass, rawURL C.jstring) C.jstring {
	return goToJString(env, core.ProbeJSON(jstringToGo(env, rawURL)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeProbeTorrentFileJson
func Java_dev_vivazipline_engine_NativeBridge_nativeProbeTorrentFileJson(env *C.JNIEnv, cls C.jclass, filePath C.jstring) C.jstring {
	return goToJString(env, core.ProbeTorrentFileJSON(jstringToGo(env, filePath)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeAddDownloadJson
func Java_dev_vivazipline_engine_NativeBridge_nativeAddDownloadJson(env *C.JNIEnv, cls C.jclass, reqJSON C.jstring) C.jstring {
	return goToJString(env, core.AddDownloadJSON(jstringToGo(env, reqJSON)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeSetTorrentOptionsJson
func Java_dev_vivazipline_engine_NativeBridge_nativeSetTorrentOptionsJson(env *C.JNIEnv, cls C.jclass, id C.jstring, reqJSON C.jstring) C.jstring {
	return goToJString(env, core.SetTorrentOptionsJSON(jstringToGo(env, id), jstringToGo(env, reqJSON)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeRecheckTorrent
func Java_dev_vivazipline_engine_NativeBridge_nativeRecheckTorrent(env *C.JNIEnv, cls C.jclass, id C.jstring) {
	core.RecheckTorrent(jstringToGo(env, id))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeStart
func Java_dev_vivazipline_engine_NativeBridge_nativeStart(env *C.JNIEnv, cls C.jclass, id C.jstring) {
	core.Start(jstringToGo(env, id))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativePause
func Java_dev_vivazipline_engine_NativeBridge_nativePause(env *C.JNIEnv, cls C.jclass, id C.jstring) {
	core.Pause(jstringToGo(env, id))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeDelete
func Java_dev_vivazipline_engine_NativeBridge_nativeDelete(env *C.JNIEnv, cls C.jclass, id C.jstring, withFile C.jboolean) {
	core.Delete(jstringToGo(env, id), withFile != 0)
}

//export Java_dev_vivazipline_engine_NativeBridge_nativePauseAll
func Java_dev_vivazipline_engine_NativeBridge_nativePauseAll(env *C.JNIEnv, cls C.jclass) {
	core.PauseAll()
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeResumeAll
func Java_dev_vivazipline_engine_NativeBridge_nativeResumeAll(env *C.JNIEnv, cls C.jclass) {
	core.ResumeAll()
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeSettingsJson
func Java_dev_vivazipline_engine_NativeBridge_nativeSettingsJson(env *C.JNIEnv, cls C.jclass) C.jstring {
	return goToJString(env, core.SettingsJSON())
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeUpdateSettingsJson
func Java_dev_vivazipline_engine_NativeBridge_nativeUpdateSettingsJson(env *C.JNIEnv, cls C.jclass, reqJSON C.jstring) C.jstring {
	return goToJString(env, core.UpdateSettingsJSON(jstringToGo(env, reqJSON)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeCheckUpdateJson
func Java_dev_vivazipline_engine_NativeBridge_nativeCheckUpdateJson(env *C.JNIEnv, cls C.jclass) C.jstring {
	return goToJString(env, core.CheckUpdateJSON())
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeReplaceUrlJson
func Java_dev_vivazipline_engine_NativeBridge_nativeReplaceUrlJson(env *C.JNIEnv, cls C.jclass, id, newURL C.jstring) C.jstring {
	return goToJString(env, core.ReplaceURLJSON(jstringToGo(env, id), jstringToGo(env, newURL)))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeRedownload
func Java_dev_vivazipline_engine_NativeBridge_nativeRedownload(env *C.JNIEnv, cls C.jclass, id C.jstring) {
	core.Redownload(jstringToGo(env, id))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeClearCompleted
func Java_dev_vivazipline_engine_NativeBridge_nativeClearCompleted(env *C.JNIEnv, cls C.jclass) C.jint {
	return C.jint(core.ClearCompleted())
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeClearHistory
func Java_dev_vivazipline_engine_NativeBridge_nativeClearHistory(env *C.JNIEnv, cls C.jclass, withFiles C.jboolean) C.jint {
	return C.jint(core.ClearHistory(withFiles != 0))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeToggleTorrentShareJson
func Java_dev_vivazipline_engine_NativeBridge_nativeToggleTorrentShareJson(env *C.JNIEnv, cls C.jclass, id C.jstring, stop C.jboolean) C.jstring {
	return goToJString(env, core.ToggleTorrentShareJSON(jstringToGo(env, id), stop != 0))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeUnpackNow
func Java_dev_vivazipline_engine_NativeBridge_nativeUnpackNow(env *C.JNIEnv, cls C.jclass, id C.jstring) {
	core.UnpackNow(jstringToGo(env, id))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeSetQueue
func Java_dev_vivazipline_engine_NativeBridge_nativeSetQueue(env *C.JNIEnv, cls C.jclass, id, qid C.jstring) {
	core.SetQueue(jstringToGo(env, id), jstringToGo(env, qid))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeStartQueue
func Java_dev_vivazipline_engine_NativeBridge_nativeStartQueue(env *C.JNIEnv, cls C.jclass, qid C.jstring) {
	core.StartQueue(jstringToGo(env, qid))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeStopQueue
func Java_dev_vivazipline_engine_NativeBridge_nativeStopQueue(env *C.JNIEnv, cls C.jclass, qid C.jstring) {
	core.StopQueue(jstringToGo(env, qid))
}

//export Java_dev_vivazipline_engine_NativeBridge_nativeEncodeQrJson
func Java_dev_vivazipline_engine_NativeBridge_nativeEncodeQrJson(env *C.JNIEnv, cls C.jclass, text C.jstring) C.jstring {
	return goToJString(env, core.EncodeQRJSON(jstringToGo(env, text)))
}
