package dev.vivazipline.engine

import android.util.Base64
import org.json.JSONArray
import org.json.JSONObject

data class TorrentFileItem(
    val index: Int,
    val path: String,
    val size: Long,
    val skip: Boolean = false,
    val done: Double = 0.0,
    val prio: Int = 0,
)

data class TorrentPeerItem(
    val addr: String,
    val client: String,
    val have: Double,
    val down: Double,
    val up: Double,
    val flags: String = "",
    val marks: String = "",
)

data class TorrentTrackerItem(
    val tier: Int = 0,
    val url: String = "",
    val status: String = "",
    val warning: String = "",
    val seeders: Int = 0,
    val peers: Int = 0,
    val fails: Int = 0,
)

data class TorrentInfo(
    val hash: String = "",
    val peers: Int = 0,
    val seeds: Int = 0,
    val known: Int = 0,
    val up: Double = 0.0,
    val uploaded: Long = 0L,
    val ratio: Double = 0.0,
    val seeding: Boolean = false,
    val held: Boolean = false,
    val needMeta: Boolean = false,
    val metaPct: Int = 0,
    val isPrivate: Boolean = false,
    val pieceMap: ByteArray = ByteArray(0),
    val trackers: List<TorrentTrackerItem> = emptyList(),
    val peerList: List<TorrentPeerItem> = emptyList(),
    val files: List<TorrentFileItem> = emptyList(),
    val fileCount: Int = 0,
    val magnet: String = "",
    val checking: Boolean = false,
    val checkPct: Int = 0,
    val seq: Boolean = false,
    val ends: Boolean = false,
    val stopRatio: Double = 0.0,
)

data class TorrentProbeInfo(
    val url: String = "",
    val hash: String = "",
    val name: String = "",
    val dir: String = "",
    val size: Long = -1L,
    val needMeta: Boolean = false,
    val isPrivate: Boolean = false,
    val comment: String = "",
    val trackers: Int = 0,
    val pieces: Int = 0,
    val pieceLen: Long = 0L,
    val fileCount: Int = 0,
    val existsName: String = "",
    val files: List<TorrentFileItem> = emptyList(),
    val error: String = "",
)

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
    val queue: String = "",
    val added: Long = 0L,
    val torrent: TorrentInfo? = null,
)

data class QueueItem(
    val id: String = "",
    val name: String = "",
    val count: Int = 0,
    val running: Boolean = false,
)

data class CloudFileItem(
    val name: String = "",
    val size: Long = -1L,
)

data class CloudFolderInfo(
    val name: String = "",
    val size: Long = -1L,
    val service: String = "",
    val more: Boolean = false,
    val files: List<CloudFileItem> = emptyList(),
)

data class QrMatrix(
    val ok: Boolean = false,
    val size: Int = 0,
    val rows: List<String> = emptyList(),
    val error: String = "",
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
    val queues: List<QueueItem> = emptyList(),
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
    val torrent: TorrentProbeInfo? = null,
    val cloud: CloudFolderInfo? = null,
    val error: String = "",
)

data class EngineSettings(
    val downloadDir: String = "",
    val categoryFolders: Boolean = false,
    val unpackOn: Boolean = false,
    val conns: Int = 16,
    val maxActive: Int = 6,
    val speedLimitOn: Boolean = false,
    val speedLimitKB: Int = 1024,
    val theme: String = "light",
    val lang: String = "ru",
    val autoCheck: Boolean = true,
    val torMaxPeers: Int = 60,
    val torUpKB: Int = 0,
    val torStopRatio: Double = 0.0,
    val torNoDHT: Boolean = false,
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
        val queues = mutableListOf<QueueItem>()
        val qArr = root.optJSONArray("queues") ?: JSONArray()
        for (i in 0 until qArr.length()) {
            val q = qArr.optJSONObject(i) ?: continue
            queues.add(
                QueueItem(
                    id = q.optString("id"),
                    name = q.optString("name"),
                    count = q.optInt("count", 0),
                    running = q.optBoolean("running", false),
                )
            )
        }
        val upd = root.optJSONObject("update")?.let { parseUpdate(it) }
        return SnapshotState(
            version = root.optString("version"),
            totalSpeed = root.optDouble("totalSpeed", 0.0),
            downloads = dls,
            queues = queues,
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
        val cloudObj = root.optJSONObject("cloud")?.let { co ->
            val cfFiles = mutableListOf<CloudFileItem>()
            val cfa = co.optJSONArray("files")
            if (cfa != null) {
                for (i in 0 until cfa.length()) {
                    val f = cfa.optJSONObject(i) ?: continue
                    cfFiles.add(CloudFileItem(name = f.optString("name"), size = f.optLong("size", -1L)))
                }
            }
            CloudFolderInfo(
                name = co.optString("name"),
                size = co.optLong("size", -1L),
                service = co.optString("service"),
                more = co.optBoolean("more", false),
                files = cfFiles,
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
            torrent = root.optJSONObject("torrent")?.let { parseTorrentProbe(it) },
            cloud = cloudObj,
            error = root.optString("error"),
        )
    }

    fun probeTorrentFile(filePath: String): TorrentProbeInfo {
        val root = JSONObject(NativeBridge.nativeProbeTorrentFileJson(filePath))
        return parseTorrentProbe(root)
    }

    fun addDownload(
        url: String = "",
        torrentPath: String = "",
        name: String = "",
        dir: String = "",
        queueId: String = "",
        conns: Int = 16,
        variant: Int = 0,
        start: Boolean = true,
        headers: Map<String, String> = emptyMap(),
        selectFiles: List<Int>? = null,
        seq: Boolean = false,
        ends: Boolean = false,
        isCloudFolder: Boolean = false,
    ): ActionResult {
        val body = JSONObject().apply {
            put("url", url)
            if (torrentPath.isNotBlank()) put("torrentPath", torrentPath)
            if (name.isNotBlank()) put("name", name)
            if (dir.isNotBlank()) put("dir", dir)
            if (queueId.isNotBlank()) put("queueId", queueId)
            put("conns", conns)
            put("variant", variant)
            put("start", start)
            if (seq) put("seq", true)
            if (ends) put("ends", true)
            if (isCloudFolder) put("isCloudFolder", true)
            if (selectFiles != null) {
                val arr = JSONArray()
                selectFiles.forEach { arr.put(it) }
                put("select", arr)
            }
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

    fun setTorrentOptions(
        id: String,
        selectFiles: List<Int>? = null,
        seq: Boolean? = null,
        ends: Boolean? = null,
    ): ActionResult {
        val body = JSONObject().apply {
            if (selectFiles != null) {
                val arr = JSONArray()
                selectFiles.forEach { arr.put(it) }
                put("select", arr)
            }
            if (seq != null) put("seq", seq)
            if (ends != null) put("ends", ends)
        }
        val res = JSONObject(NativeBridge.nativeSetTorrentOptionsJson(id, body.toString()))
        return ActionResult(
            ok = res.optBoolean("ok", false),
            id = res.optString("id"),
            error = res.optString("error"),
        )
    }

    fun recheckTorrent(id: String) = NativeBridge.nativeRecheckTorrent(id)

    fun start(id: String) = NativeBridge.nativeStart(id)
    fun pause(id: String) = NativeBridge.nativePause(id)
    fun delete(id: String, withFile: Boolean) = NativeBridge.nativeDelete(id, withFile)
    fun pauseAll() = NativeBridge.nativePauseAll()
    fun resumeAll() = NativeBridge.nativeResumeAll()

    fun settings(): EngineSettings {
        val root = JSONObject(NativeBridge.nativeSettingsJson())
        return EngineSettings(
            downloadDir = root.optString("downloadDir"),
            categoryFolders = root.optBoolean("categoryFolders", false),
            unpackOn = root.optBoolean("unpackOn", false),
            conns = root.optInt("conns", 16),
            maxActive = root.optInt("maxActive", 6),
            speedLimitOn = root.optBoolean("speedLimitOn", false),
            speedLimitKB = root.optInt("speedLimitKB", 1024),
            theme = root.optString("theme", "light"),
            lang = root.optString("lang", "ru"),
            autoCheck = root.optBoolean("autoCheck", true),
            torMaxPeers = root.optInt("torMaxPeers", 60),
            torUpKB = root.optInt("torUpKB", 0),
            torStopRatio = root.optDouble("torStopRatio", 0.0),
            torNoDHT = root.optBoolean("torNoDHT", false),
        )
    }

    fun updateSettings(s: EngineSettings): ActionResult {
        val body = JSONObject().apply {
            put("downloadDir", s.downloadDir)
            put("categoryFolders", s.categoryFolders)
            put("unpackOn", s.unpackOn)
            put("conns", s.conns)
            put("maxActive", s.maxActive)
            put("speedLimitOn", s.speedLimitOn)
            put("speedLimitKB", s.speedLimitKB)
            put("theme", s.theme)
            put("lang", s.lang)
            put("autoCheck", s.autoCheck)
            put("torMaxPeers", s.torMaxPeers)
            put("torUpKB", s.torUpKB)
            put("torStopRatio", s.torStopRatio)
            put("torNoDHT", s.torNoDHT)
        }
        val res = JSONObject(NativeBridge.nativeUpdateSettingsJson(body.toString()))
        return ActionResult(ok = res.optBoolean("ok", false), error = res.optString("error"))
    }

    fun replaceUrl(id: String, newUrl: String): ActionResult {
        val res = JSONObject(NativeBridge.nativeReplaceUrlJson(id, newUrl))
        return ActionResult(ok = res.optBoolean("ok", false), id = res.optString("id"), error = res.optString("error"))
    }

    fun redownload(id: String) = NativeBridge.nativeRedownload(id)
    fun clearCompleted(): Int = NativeBridge.nativeClearCompleted()
    fun clearHistory(withFiles: Boolean): Int = NativeBridge.nativeClearHistory(withFiles)

    fun toggleTorrentShare(id: String, stop: Boolean): ActionResult {
        val res = JSONObject(NativeBridge.nativeToggleTorrentShareJson(id, stop))
        return ActionResult(ok = res.optBoolean("ok", false), id = res.optString("id"), error = res.optString("error"))
    }

    fun unpackNow(id: String) = NativeBridge.nativeUnpackNow(id)
    fun setQueue(id: String, qid: String) = NativeBridge.nativeSetQueue(id, qid)
    fun startQueue(qid: String) = NativeBridge.nativeStartQueue(qid)
    fun stopQueue(qid: String) = NativeBridge.nativeStopQueue(qid)

    fun encodeQr(text: String): QrMatrix {
        val root = JSONObject(NativeBridge.nativeEncodeQrJson(text))
        val rows = mutableListOf<String>()
        val arr = root.optJSONArray("rows")
        if (arr != null) {
            for (i in 0 until arr.length()) {
                rows.add(arr.optString(i))
            }
        }
        return QrMatrix(
            ok = root.optBoolean("ok", false),
            size = root.optInt("size", 0),
            rows = rows,
            error = root.optString("error"),
        )
    }

    fun checkUpdate(): UpdateInfo {
        val root = JSONObject(NativeBridge.nativeCheckUpdateJson())
        return parseUpdate(root)
    }

    private fun parseTorrentFiles(arr: JSONArray?): List<TorrentFileItem> {
        if (arr == null) return emptyList()
        val out = mutableListOf<TorrentFileItem>()
        for (i in 0 until arr.length()) {
            val f = arr.optJSONObject(i) ?: continue
            out.add(
                TorrentFileItem(
                    index = f.optInt("i", i),
                    path = f.optString("path"),
                    size = f.optLong("size", 0L),
                    skip = f.optBoolean("skip", false),
                    done = f.optDouble("done", 0.0),
                    prio = f.optInt("prio", 0),
                )
            )
        }
        return out
    }

    private fun parseTorrentProbe(o: JSONObject): TorrentProbeInfo = TorrentProbeInfo(
        url = o.optString("URL"),
        hash = o.optString("Hash"),
        name = o.optString("Name"),
        dir = o.optString("Dir"),
        size = o.optLong("Size", -1L),
        needMeta = o.optBoolean("NeedMeta", false),
        isPrivate = o.optBoolean("Private", false),
        comment = o.optString("Comment"),
        trackers = o.optInt("Trackers", 0),
        pieces = o.optInt("Pieces", 0),
        pieceLen = o.optLong("PieceLen", 0L),
        fileCount = o.optInt("FileCount", 0),
        existsName = o.optString("ExistsName"),
        files = parseTorrentFiles(o.optJSONArray("Files")),
        error = o.optString("Error"),
    )

    private fun parseTorrentInfo(o: JSONObject): TorrentInfo {
        val mapB64 = o.optString("map")
        val mapBytes = if (mapB64.isNotBlank()) {
            runCatching { Base64.decode(mapB64, Base64.DEFAULT) }.getOrDefault(ByteArray(0))
        } else {
            ByteArray(0)
        }
        val trList = mutableListOf<TorrentTrackerItem>()
        val trArr = o.optJSONArray("trackers")
        if (trArr != null) {
            for (i in 0 until trArr.length()) {
                val tr = trArr.optJSONObject(i) ?: continue
                trList.add(
                    TorrentTrackerItem(
                        tier = tr.optInt("tier", 0),
                        url = tr.optString("url"),
                        status = tr.optString("status"),
                        warning = tr.optString("warning"),
                        seeders = tr.optInt("seeders", 0),
                        peers = tr.optInt("peers", 0),
                        fails = tr.optInt("fails", 0),
                    )
                )
            }
        }
        val pList = mutableListOf<TorrentPeerItem>()
        val pArr = o.optJSONArray("peerList")
        if (pArr != null) {
            for (i in 0 until pArr.length()) {
                val p = pArr.optJSONObject(i) ?: continue
                pList.add(
                    TorrentPeerItem(
                        addr = p.optString("addr"),
                        client = p.optString("client"),
                        have = p.optDouble("have", 0.0),
                        down = p.optDouble("down", 0.0),
                        up = p.optDouble("up", 0.0),
                        flags = p.optString("flags"),
                        marks = p.optString("marks"),
                    )
                )
            }
        }
        return TorrentInfo(
            hash = o.optString("hash"),
            peers = o.optInt("peers", 0),
            seeds = o.optInt("seeds", 0),
            known = o.optInt("known", 0),
            up = o.optDouble("up", 0.0),
            uploaded = o.optLong("uploaded", 0L),
            ratio = o.optDouble("ratio", 0.0),
            seeding = o.optBoolean("seeding", false),
            held = o.optBoolean("held", false),
            needMeta = o.optBoolean("needMeta", false),
            metaPct = o.optInt("metaPct", 0),
            isPrivate = o.optBoolean("private", false),
            pieceMap = mapBytes,
            trackers = trList,
            peerList = pList,
            files = parseTorrentFiles(o.optJSONArray("files")),
            fileCount = o.optInt("fileCount", 0),
            magnet = o.optString("magnet"),
            checking = o.optBoolean("checking", false),
            checkPct = o.optInt("checkPct", 0),
            seq = o.optBoolean("seq", false),
            ends = o.optBoolean("ends", false),
            stopRatio = o.optDouble("stopRatio", 0.0),
        )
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
        queue = o.optString("queue"),
        added = o.optLong("added", 0L),
        torrent = o.optJSONObject("torrent")?.let { parseTorrentInfo(it) },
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
