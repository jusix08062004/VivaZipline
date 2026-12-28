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
}
