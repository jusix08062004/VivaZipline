//go:build android

#include "jni_helpers.h"

jstring vz_new_jstring_utf16(JNIEnv *env, const jchar *chars, jsize len) {
	if (chars == NULL || len == 0) {
		jchar empty = 0;
		return (*env)->NewString(env, &empty, 0);
	}
	return (*env)->NewString(env, chars, len);
}

jsize vz_get_jstring_len(JNIEnv *env, jstring s) {
	if (s == NULL) {
		return 0;
	}
	return (*env)->GetStringLength(env, s);
}

const jchar *vz_get_jstring_chars(JNIEnv *env, jstring s) {
	if (s == NULL) {
		return NULL;
	}
	return (*env)->GetStringChars(env, s, NULL);
}

void vz_release_jstring_chars(JNIEnv *env, jstring s, const jchar *chars) {
	if (s != NULL && chars != NULL) {
		(*env)->ReleaseStringChars(env, s, chars);
	}
}
