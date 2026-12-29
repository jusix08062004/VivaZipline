package dev.vivazipline.engine

object NativeBridge {
    init {
        System.loadLibrary("vivazipline")
    }

    @JvmStatic
    external fun nativeInit(dataDir: String, downloadDir: String): String

    @JvmStatic
    external fun nativeShutdown()

    @JvmStatic
    external fun nativeSnapshotJson(): String

    @JvmStatic
    external fun nativeDetailJson(id: String): String

    @JvmStatic
    external fun nativeProbeJson(rawUrl: String): String

    @JvmStatic
    external fun nativeProbeTorrentFileJson(filePath: String): String

    @JvmStatic
    external fun nativeAddDownloadJson(reqJson: String): String

    @JvmStatic
    external fun nativeSetTorrentOptionsJson(id: String, reqJson: String): String

    @JvmStatic
    external fun nativeRecheckTorrent(id: String)

    @JvmStatic
    external fun nativeStart(id: String)

    @JvmStatic
    external fun nativePause(id: String)

    @JvmStatic
    external fun nativeDelete(id: String, withFile: Boolean)

    @JvmStatic
    external fun nativePauseAll()

    @JvmStatic
    external fun nativeResumeAll()

    @JvmStatic
    external fun nativeSettingsJson(): String

    @JvmStatic
    external fun nativeUpdateSettingsJson(reqJson: String): String

    @JvmStatic
    external fun nativeCheckUpdateJson(): String

    @JvmStatic
    external fun nativeReplaceUrlJson(id: String, newUrl: String): String

    @JvmStatic
    external fun nativeRedownload(id: String)

    @JvmStatic
    external fun nativeClearCompleted(): Int

    @JvmStatic
    external fun nativeClearHistory(withFiles: Boolean): Int

    @JvmStatic
    external fun nativeToggleTorrentShareJson(id: String, stop: Boolean): String

    @JvmStatic
    external fun nativeUnpackNow(id: String)

    @JvmStatic
    external fun nativeSetQueue(id: String, qid: String)

    @JvmStatic
    external fun nativeStartQueue(qid: String)

    @JvmStatic
    external fun nativeStopQueue(qid: String)

    @JvmStatic
    external fun nativeEncodeQrJson(text: String): String
}
