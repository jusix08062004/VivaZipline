package dev.vivazipline.engine

import org.json.JSONArray
import org.json.JSONObject

data class DownloadItem(
    val id: String,
    val url: String,
    val name: String,
    val dir: String,
    val category: String,
    val size: Long,
    val done: Long,
    val speed: Double,
    val progressPct: Double,
    val etaSeconds: Long,
    val status: String,
    val error: String = "",
    val resumable: Boolean = false,
    val workers: Int = 0,
    val conns: Int = 16,
    val kind: String = "",
    val added: Long = 0L,
)

data class UpdateInfo(
    val current: String = "",
    val version: String = "",
    val page: String = "",
    val asset: String = "",
    val url: String = "",
    val error: String = "",
    val checked: Long = 0L,
    val notes: List<String> = emptyList(),
)

data class SnapshotState(
    val version: String = "",
    val totalSpeed: Double = 0.0,
    val downloads: List<DownloadItem> = emptyList(),
    val activeCount: Int = 0,
    val doneCount: Int = 0,
    val update: UpdateInfo? = null,
)

data class SegmentInfo(
    val start: Long,
    val end: Long,
    val pos: Long,
    val state: String,
) {
    val fraction: Float
        get() {
            val len = (end - start + 1L).coerceAtLeast(1L)
            return when {
                state == "done" || pos > end -> 1f
                pos <= start -> 0f
                else -> ((pos - start).toFloat() / len.toFloat()).coerceIn(0f, 1f)
            }
        }
}

data class ConnLogItem(
    val time: String,
    val level: String,
    val message: String,
)

data class DownloadDetail(
    val ok: Boolean = false,
    val error: String = "",
    val item: DownloadItem? = null,
    val segments: List<SegmentInfo> = emptyList(),
    val logs: List<ConnLogItem> = emptyList(),
)

data class StreamVariant(
    val label: String,
    val bandwidth: Int,
    val resolution: String,
)

data class ProbeResult(
    val url: String = "",
    val name: String = "",
    val dir: String = "",
    val category: String = "",
    val size: Long = -1L,
    val resumable: Boolean = false,
    val kind: String = "",
    val mime: String = "",
    val isTorrent: Boolean = false,
    val variants: List<StreamVariant> = emptyList(),
    val error: String = "",
)

data class EngineSettings(
    val downloadDir: String = "",
    val conns: Int = 16,
    val maxActive: Int = 6,
    val speedLimitOn: Boolean = false,
    val speedLimitKB: Int = 1024,
    val theme: String = "light",
    val lang: String = "ru",
    val autoCheck: Boolean = true,
)

data class ActionResult(
    val ok: Boolean = false,
    val id: String = "",
    val error: String = "",
)

object ZiplineEngine {
    fun init(dataDir: String, downloadDir: String): Result<Unit> {
        val err = NativeBridge.nativeInit(dataDir, downloadDir)
        return if (err.isBlank()) Result.success(Unit) else Result.failure(IllegalStateException(err))
    }

    fun shutdown() = NativeBridge.nativeShutdown()

    fun snapshot(): SnapshotState {
        val root = JSONObject(NativeBridge.nativeSnapshotJson())
        val dls = mutableListOf<DownloadItem>()
        val arr = root.optJSONArray("downloads") ?: JSONArray()
        for (i in 0 until arr.length()) {
            dls.add(parseDownload(arr.getJSONObject(i)))
        }
        val upd = root.optJSONObject("update")?.let { parseUpdate(it) }
        return SnapshotState(
            version = root.optString("version"),
            totalSpeed = root.optDouble("totalSpeed", 0.0),
            downloads = dls,
            activeCount = root.optInt("activeCount", 0),
            doneCount = root.optInt("doneCount", 0),
            update = upd,
        )
    }

    fun detail(id: String): DownloadDetail {
        val root = JSONObject(NativeBridge.nativeDetailJson(id))
        val segs = mutableListOf<SegmentInfo>()
        val segArr = root.optJSONArray("segments") ?: JSONArray()
        for (i in 0 until segArr.length()) {
            val s = segArr.getJSONObject(i)
            segs.add(
                SegmentInfo(
                    start = s.optLong("start"),
                    end = s.optLong("end"),
                    pos = s.optLong("pos"),
                    state = s.optString("state"),
                )
            )
        }
        val logs = mutableListOf<ConnLogItem>()
        val logArr = root.optJSONArray("logs") ?: JSONArray()
        for (i in 0 until logArr.length()) {
            val l = logArr.getJSONObject(i)
            logs.add(
                ConnLogItem(
                    time = l.optString("Time"),
                    level = l.optString("Level"),
                    message = l.optString("Message"),
                )
            )
        }
        return DownloadDetail(
            ok = root.optBoolean("ok", false),
            error = root.optString("error"),
            item = root.optJSONObject("item")?.let { parseDownload(it) },
            segments = segs,
            logs = logs,
        )
    }

    fun probe(rawUrl: String): ProbeResult {
        val root = JSONObject(NativeBridge.nativeProbeJson(rawUrl))
        val vars = mutableListOf<StreamVariant>()
        val varArr = root.optJSONArray("variants") ?: JSONArray()
        for (i in 0 until varArr.length()) {
            val v = varArr.getJSONObject(i)
            vars.add(
                StreamVariant(
                    label = v.optString("Label"),
                    bandwidth = v.optInt("Bandwidth"),
                    resolution = v.optString("Resolution"),
                )
            )
        }
        return ProbeResult(
            url = root.optString("url", rawUrl),
            name = root.optString("name"),
            dir = root.optString("dir"),
            category = root.optString("category"),
            size = root.optLong("size", -1L),
            resumable = root.optBoolean("resumable", false),
            kind = root.optString("kind"),
            mime = root.optString("mime"),
            isTorrent = root.optBoolean("isTorrent", false),
            variants = vars,
            error = root.optString("error"),
        )
    }

    fun addDownload(
        url: String = "",
        torrentPath: String = "",
        name: String = "",
        dir: String = "",
        conns: Int = 16,
        variant: Int = 0,
        start: Boolean = true,
        headers: Map<String, String> = emptyMap(),
    ): ActionResult {
        val body = JSONObject().apply {
            put("url", url)
            if (torrentPath.isNotBlank()) put("torrentPath", torrentPath)
            if (name.isNotBlank()) put("name", name)
            if (dir.isNotBlank()) put("dir", dir)
            put("conns", conns)
            put("variant", variant)
            put("start", start)
            if (headers.isNotEmpty()) {
                val hdrObj = JSONObject()
                headers.forEach { (k, v) -> if (k.isNotBlank() && v.isNotBlank()) hdrObj.put(k, v) }
                put("headers", hdrObj)
            }
        }
        val res = JSONObject(NativeBridge.nativeAddDownloadJson(body.toString()))
        return ActionResult(
            ok = res.optBoolean("ok", false),
            id = res.optString("id"),
            error = res.optString("error"),
        )
    }

    fun start(id: String) = NativeBridge.nativeStart(id)
    fun pause(id: String) = NativeBridge.nativePause(id)
    fun delete(id: String, withFile: Boolean) = NativeBridge.nativeDelete(id, withFile)
    fun pauseAll() = NativeBridge.nativePauseAll()
    fun resumeAll() = NativeBridge.nativeResumeAll()

    fun settings(): EngineSettings {
        val root = JSONObject(NativeBridge.nativeSettingsJson())
        return EngineSettings(
            downloadDir = root.optString("downloadDir"),
            conns = root.optInt("conns", 16),
            maxActive = root.optInt("maxActive", 6),
            speedLimitOn = root.optBoolean("speedLimitOn", false),
            speedLimitKB = root.optInt("speedLimitKB", 1024),
            theme = root.optString("theme", "light"),
            lang = root.optString("lang", "ru"),
            autoCheck = root.optBoolean("autoCheck", true),
        )
    }

    fun updateSettings(s: EngineSettings): ActionResult {
        val body = JSONObject().apply {
            put("downloadDir", s.downloadDir)
            put("conns", s.conns)
            put("maxActive", s.maxActive)
            put("speedLimitOn", s.speedLimitOn)
            put("speedLimitKB", s.speedLimitKB)
            put("theme", s.theme)
            put("lang", s.lang)
            put("autoCheck", s.autoCheck)
        }
        val res = JSONObject(NativeBridge.nativeUpdateSettingsJson(body.toString()))
        return ActionResult(ok = res.optBoolean("ok", false), error = res.optString("error"))
    }

    fun checkUpdate(): UpdateInfo {
        val root = JSONObject(NativeBridge.nativeCheckUpdateJson())
        return parseUpdate(root)
    }

    private fun parseDownload(o: JSONObject): DownloadItem = DownloadItem(
        id = o.optString("id"),
        url = o.optString("url"),
        name = o.optString("name"),
        dir = o.optString("dir"),
        category = o.optString("category"),
        size = o.optLong("size", -1L),
        done = o.optLong("done", 0L),
        speed = o.optDouble("speed", 0.0),
        progressPct = o.optDouble("progressPct", 0.0),
        etaSeconds = o.optLong("etaSeconds", 0L),
        status = o.optString("status"),
        error = o.optString("error"),
        resumable = o.optBoolean("resumable", false),
        workers = o.optInt("workers", 0),
        conns = o.optInt("conns", 16),
        kind = o.optString("kind"),
        added = o.optLong("added", 0L),
    )

    private fun parseUpdate(o: JSONObject): UpdateInfo {
        val notes = mutableListOf<String>()
        val arr = o.optJSONArray("notes") ?: JSONArray()
        for (i in 0 until arr.length()) {
            notes.add(arr.optString(i))
        }
        return UpdateInfo(
            current = o.optString("current"),
            version = o.optString("version"),
            page = o.optString("page"),
            asset = o.optString("asset"),
            url = o.optString("url"),
            error = o.optString("error"),
            checked = o.optLong("checked", 0L),
            notes = notes,
        )
    }
}
