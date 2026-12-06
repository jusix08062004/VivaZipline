package dev.vivazipline.app

import android.Manifest
import android.content.ContentValues
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Environment
import android.provider.MediaStore
import android.provider.OpenableColumns
import android.webkit.MimeTypeMap
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.AttachFile
import androidx.compose.material.icons.rounded.Brightness4
import androidx.compose.material.icons.rounded.Brightness7
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Download
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Info
import androidx.compose.material.icons.rounded.OpenInNew
import androidx.compose.material.icons.rounded.Pause
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Checkbox
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import dev.vivazipline.engine.DownloadDetail
import dev.vivazipline.engine.DownloadItem
import dev.vivazipline.engine.EngineSettings
import dev.vivazipline.engine.ProbeResult
import dev.vivazipline.engine.SnapshotState
import dev.vivazipline.engine.UpdateInfo
import dev.vivazipline.engine.ZiplineEngine
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File
import java.io.FileOutputStream
import java.util.Locale
import kotlin.math.roundToInt

private data class MobileStrings(
    val all: String,
    val active: String,
    val completed: String,
    val torrents: String,
    val video: String,
    val searchHint: String,
    val emptyTitle: String,
    val emptySub: String,
    val addLink: String,
    val urlHint: String,
    val pickTorrent: String,
    val probeBtn: String,
    val probing: String,
    val fileNameLabel: String,
    val threadsFmt: String,
    val startNow: String,
    val addPaused: String,
    val cancel: String,
    val save: String,
    val close: String,
    val settingsTitle: String,
    val maxActiveLabel: String,
    val speedLimitOn: String,
    val speedLimitKB: String,
    val themeLabel: String,
    val languageLabel: String,
    val autoCheck: String,
    val aboutTitle: String,
    val checkUpdates: String,
    val upToDate: String,
    val updateAvailFmt: String,
    val segmentsHeader: String,
    val logsHeader: String,
    val noLogs: String,
    val openFile: String,
    val exportDownloads: String,
    val exportedToast: String,
    val deleteTitle: String,
    val deleteWithFile: String,
    val deleteBtn: String,
    val etaDone: String,
    val pauseAll: String,
    val resumeAll: String,
)

private fun mobileStrings(lang: String): MobileStrings = when (lang) {
    "en" -> MobileStrings(
        all = "All",
        active = "Active",
        completed = "Done",
        torrents = "Torrents",
        video = "Video",
        searchHint = "Search by name or URL...",
        emptyTitle = "No downloads yet",
        emptySub = "Tap + to add a link, magnet or .torrent file",
        addLink = "Add Download",
        urlHint = "HTTP(S), FTP, Magnet, HLS/DASH link",
        pickTorrent = "Pick .torrent",
        probeBtn = "Analyze",
        probing = "Analyzing...",
        fileNameLabel = "Filename",
        threadsFmt = "Connections: %d",
        startNow = "Download",
        addPaused = "Add paused",
        cancel = "Cancel",
        save = "Save",
        close = "Close",
        settingsTitle = "Settings",
        maxActiveLabel = "Max active downloads",
        speedLimitOn = "Speed limit",
        speedLimitKB = "Limit (KB/s)",
        themeLabel = "Theme",
        languageLabel = "Language",
        autoCheck = "Auto-check updates",
        aboutTitle = "About VivaZipline",
        checkUpdates = "Check updates",
        upToDate = "You're up to date",
        updateAvailFmt = "Version %s available",
        segmentsHeader = "Segments",
        logsHeader = "Connection Logs",
        noLogs = "No connection logs yet",
        openFile = "Open",
        exportDownloads = "Save to Downloads",
        exportedToast = "Saved to Downloads",
        deleteTitle = "Delete download?",
        deleteWithFile = "Also delete downloaded file",
        deleteBtn = "Delete",
        etaDone = "Done",
        pauseAll = "Pause all",
        resumeAll = "Resume all",
    )

    else -> MobileStrings(
        all = "Все",
        active = "Активные",
        completed = "Готовые",
        torrents = "Торренты",
        video = "Видео",
        searchHint = "Поиск по имени или URL...",
        emptyTitle = "Список загрузок пуст",
        emptySub = "Нажмите +, чтобы добавить ссылку, magnet или .torrent",
        addLink = "Добавить загрузку",
        urlHint = "Ссылка HTTP(S), FTP, Magnet, HLS/DASH",
        pickTorrent = "Выбрать .torrent",
        probeBtn = "Проверить",
        probing = "Проверка...",
        fileNameLabel = "Имя файла",
        threadsFmt = "Потоков: %d",
        startNow = "Скачать",
        addPaused = "На паузе",
        cancel = "Отмена",
        save = "Сохранить",
        close = "Закрыть",
        settingsTitle = "Настройки",
        maxActiveLabel = "Макс. активных загрузок",
        speedLimitOn = "Ограничение скорости",
        speedLimitKB = "Лимит (КБ/с)",
        themeLabel = "Тема",
        languageLabel = "Язык",
        autoCheck = "Автопроверка обновлений",
        aboutTitle = "О программе VivaZipline",
        checkUpdates = "Проверить обновления",
        upToDate = "Установлена актуальная версия",
        updateAvailFmt = "Доступна версия %s",
        segmentsHeader = "Сегменты",
        logsHeader = "Логи подключений",
        noLogs = "Логов подключений пока нет",
        openFile = "Открыть",
        exportDownloads = "В «Загрузки»",
        exportedToast = "Сохранено в папку «Загрузки»",
        deleteTitle = "Удалить загрузку?",
        deleteWithFile = "Удалить также файл с устройства",
        deleteBtn = "Удалить",
        etaDone = "Готово",
        pauseAll = "Пауза всем",
        resumeAll = "Продолжить",
    )
}

class MainActivity : ComponentActivity() {
    private val pendingUrl = mutableStateOf("")

    private val notifPermissionLauncher = registerForActivityResult(
        ActivityResultContracts.RequestPermission(),
    ) { }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val dataDir = File(filesDir, "zipline").absolutePath
        val dlDir = (getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS) ?: File(filesDir, "downloads")).absolutePath
        ZiplineEngine.init(dataDir, dlDir)

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            if (ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
                notifPermissionLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
            }
        }
        handleIncomingIntent(intent)

        setContent {
            VivaZiplineMobileApp(
                incomingUrl = pendingUrl.value,
                onConsumeIncomingUrl = { pendingUrl.value = "" },
            )
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        handleIncomingIntent(intent)
    }

    override fun onDestroy() {
        super.onDestroy()
        if (isFinishing) {
            ZiplineEngine.shutdown()
        }
    }

    private fun handleIncomingIntent(intent: Intent?) {
        if (intent == null) return
        val candidate = when (intent.action) {
            Intent.ACTION_VIEW -> intent.dataString
            Intent.ACTION_SEND -> intent.getStringExtra(Intent.EXTRA_TEXT)
            else -> null
        }?.trim()
        if (!candidate.isNullOrEmpty()) {
            pendingUrl.value = candidate
        }
    }
}

@Composable
private fun themeColors(themeId: String) = when (themeId) {
    "dark" -> darkColorScheme(
        primary = Color(0xFF38BDF8),
        secondary = Color(0xFF818CF8),
        background = Color(0xFF0F172A),
        surface = Color(0xFF1E293B),
    )
    "ocean" -> lightColorScheme(
        primary = Color(0xFF0284C7),
        secondary = Color(0xFF0369A1),
        background = Color(0xFFF0F6FC),
        surface = Color(0xFFFAFDFF),
    )
    "emerald" -> darkColorScheme(
        primary = Color(0xFF10B981),
        secondary = Color(0xFF34D399),
        background = Color(0xFF0B1F17),
        surface = Color(0xFF122C21),
    )
    "sunset" -> darkColorScheme(
        primary = Color(0xFFFB7185),
        secondary = Color(0xFFF59E0B),
        background = Color(0xFF1F1118),
        surface = Color(0xFF2D1924),
    )
    "nord" -> darkColorScheme(
        primary = Color(0xFF88C0D0),
        secondary = Color(0xFF81A1C1),
        background = Color(0xFF2E3440),
        surface = Color(0xFF3B4252),
    )
    else -> lightColorScheme(
        primary = Color(0xFF0284C7),
        secondary = Color(0xFF0EA5E9),
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun VivaZiplineMobileApp(
    incomingUrl: String,
    onConsumeIncomingUrl: () -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    var snap by remember { mutableStateOf(SnapshotState()) }
    var settings by remember { mutableStateOf(EngineSettings()) }
    var category by remember { mutableIntStateOf(0) }
    var query by remember { mutableStateOf("") }
    var showSearch by remember { mutableStateOf(false) }

    var addOpen by remember { mutableStateOf(false) }
    var addInitialUrl by remember { mutableStateOf("") }
    var addInitialTorrent by remember { mutableStateOf("") }
    var settingsOpen by remember { mutableStateOf(false) }
    var aboutOpen by remember { mutableStateOf(false) }
    var selectedDetailId by remember { mutableStateOf<String?>(null) }
    var deleteCandidate by remember { mutableStateOf<DownloadItem?>(null) }

    LaunchedEffect(Unit) {
        withContext(Dispatchers.IO) {
            settings = ZiplineEngine.settings()
        }
        while (true) {
            val next = withContext(Dispatchers.IO) { ZiplineEngine.snapshot() }
            snap = next
            DownloadForegroundService.sync(context, next.activeCount, next.totalSpeed)
            delay(if (next.activeCount > 0) 350L else 1200L)
        }
    }

    LaunchedEffect(incomingUrl) {
        if (incomingUrl.isNotBlank()) {
            addInitialUrl = incomingUrl
            addInitialTorrent = ""
            addOpen = true
            onConsumeIncomingUrl()
        }
    }

    val str = mobileStrings(settings.lang)
    val isDarkTheme = settings.theme in listOf("dark", "emerald", "sunset", "nord")

    val filtered = remember(snap.downloads, category, query) {
        snap.downloads.filter { item ->
            val catMatch = when (category) {
                1 -> item.status in listOf("downloading", "connecting", "queued")
                2 -> item.status == "completed"
                3 -> item.kind == "torrent"
                4 -> item.category.equals("Video", ignoreCase = true) || item.kind == "hls"
                else -> true
            }
            val q = query.trim().lowercase(Locale.ROOT)
            val queryMatch = q.isEmpty() || item.name.lowercase(Locale.ROOT).contains(q) || item.url.lowercase(Locale.ROOT).contains(q)
            catMatch && queryMatch
        }
    }

    MaterialTheme(colorScheme = themeColors(settings.theme)) {
        Scaffold(
            topBar = {
                TopAppBar(
                    title = {
                        Column {
                            Text("VivaZipline", fontWeight = FontWeight.Bold, fontSize = 18.sp)
                            if (snap.activeCount > 0) {
                                Text(
                                    text = "${snap.activeCount} • ${formatSpeed(snap.totalSpeed)}",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = MaterialTheme.colorScheme.primary,
                                )
                            }
                        }
                    },
                    actions = {
                        if (snap.downloads.isNotEmpty()) {
                            IconButton(onClick = {
                                scope.launch(Dispatchers.IO) {
                                    if (snap.activeCount > 0) ZiplineEngine.pauseAll() else ZiplineEngine.resumeAll()
                                }
                            }) {
                                Icon(
                                    imageVector = if (snap.activeCount > 0) Icons.Rounded.Pause else Icons.Rounded.PlayArrow,
                                    contentDescription = if (snap.activeCount > 0) str.pauseAll else str.resumeAll,
                                )
                            }
                        }
                        IconButton(onClick = { showSearch = !showSearch }) {
                            Icon(Icons.Rounded.Search, contentDescription = str.searchHint)
                        }
                        IconButton(onClick = {
                            val nextTheme = if (isDarkTheme) "light" else "dark"
                            val updated = settings.copy(theme = nextTheme)
                            settings = updated
                            scope.launch(Dispatchers.IO) { ZiplineEngine.updateSettings(updated) }
                        }) {
                            Icon(
                                imageVector = if (isDarkTheme) Icons.Rounded.Brightness7 else Icons.Rounded.Brightness4,
                                contentDescription = str.themeLabel,
                            )
                        }
                        IconButton(onClick = { settingsOpen = true }) {
                            Icon(Icons.Rounded.Settings, contentDescription = str.settingsTitle)
                        }
                        IconButton(onClick = { aboutOpen = true }) {
                            Icon(Icons.Rounded.Info, contentDescription = str.aboutTitle)
                        }
                    },
                )
            },
            floatingActionButton = {
                FloatingActionButton(onClick = {
                    addInitialUrl = ""
                    addInitialTorrent = ""
                    addOpen = true
                }) {
                    Icon(Icons.Rounded.Add, contentDescription = str.addLink)
                }
            },
        ) { innerPadding ->
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(innerPadding),
            ) {
                if (showSearch) {
                    OutlinedTextField(
                        value = query,
                        onValueChange = { query = it },
                        placeholder = { Text(str.searchHint) },
                        singleLine = true,
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 12.dp, vertical = 6.dp),
                    )
                }

                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .horizontalScroll(rememberScrollState())
                        .padding(horizontal = 12.dp, vertical = 6.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    listOf(str.all, str.active, str.completed, str.torrents, str.video).forEachIndexed { idx, label ->
                        FilterChip(
                            selected = category == idx,
                            onClick = { category = idx },
                            label = { Text(label) },
                        )
                    }
                }

                if (filtered.isEmpty()) {
                    Box(
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(24.dp),
                        contentAlignment = Alignment.Center,
                    ) {
                        Column(horizontalAlignment = Alignment.CenterHorizontally) {
                            Icon(
                                Icons.Rounded.Download,
                                contentDescription = null,
                                modifier = Modifier.size(56.dp),
                                tint = MaterialTheme.colorScheme.primary.copy(alpha = 0.65f),
                            )
                            Spacer(Modifier.height(12.dp))
                            Text(str.emptyTitle, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
                            Spacer(Modifier.height(6.dp))
                            Text(
                                str.emptySub,
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                } else {
                    LazyColumn(
                        modifier = Modifier.fillMaxSize(),
                        contentPadding = PaddingValues(12.dp),
                        verticalArrangement = Arrangement.spacedBy(10.dp),
                    ) {
                        items(filtered, key = { it.id }) { item ->
                            DownloadCard(
                                item = item,
                                str = str,
                                onClick = { selectedDetailId = item.id },
                                onToggleStartPause = {
                                    scope.launch(Dispatchers.IO) {
                                        if (item.status == "downloading" || item.status == "connecting" || item.status == "queued") {
                                            ZiplineEngine.pause(item.id)
                                        } else {
                                            ZiplineEngine.start(item.id)
                                        }
                                    }
                                },
                                onOpen = { openDownloadedFile(context, item) },
                                onExport = {
                                    scope.launch(Dispatchers.IO) {
                                        val ok = exportToPublicDownloads(context, item)
                                        withContext(Dispatchers.Main) {
                                            if (ok) {
                                                Toast.makeText(context, str.exportedToast, Toast.LENGTH_SHORT).show()
                                            }
                                        }
                                    }
                                },
                                onDelete = { deleteCandidate = item },
                            )
                        }
                    }
                }
            }
        }

        if (addOpen) {
            AddDownloadDialog(
                str = str,
                initialUrl = addInitialUrl,
                initialTorrentPath = addInitialTorrent,
                defaultConns = settings.conns,
                onDismiss = { addOpen = false },
                onAdded = {
                    addOpen = false
                    scope.launch(Dispatchers.IO) { snap = ZiplineEngine.snapshot() }
                },
            )
        }

        selectedDetailId?.let { id ->
            DetailBottomSheet(
                downloadId = id,
                str = str,
                onDismiss = { selectedDetailId = null },
            )
        }

        if (settingsOpen) {
            SettingsDialog(
                str = str,
                initial = settings,
                onDismiss = { settingsOpen = false },
                onSave = { updated ->
                    settings = updated
                    settingsOpen = false
                    scope.launch(Dispatchers.IO) { ZiplineEngine.updateSettings(updated) }
                },
            )
        }

        if (aboutOpen) {
            AboutDialog(
                str = str,
                version = snap.version.ifBlank { "0.4.10" },
                initialUpdate = snap.update,
                onDismiss = { aboutOpen = false },
            )
        }

        deleteCandidate?.let { victim ->
            var withFile by remember { mutableStateOf(false) }
            AlertDialog(
                onDismissRequest = { deleteCandidate = null },
                title = { Text(str.deleteTitle) },
                text = {
                    Column {
                        Text(victim.name, fontWeight = FontWeight.Medium)
                        Spacer(Modifier.height(8.dp))
                        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.clickable { withFile = !withFile }) {
                            Checkbox(checked = withFile, onCheckedChange = { withFile = it })
                            Text(str.deleteWithFile)
                        }
                    }
                },
                confirmButton = {
                    Button(onClick = {
                        deleteCandidate = null
                        scope.launch(Dispatchers.IO) {
                            ZiplineEngine.delete(victim.id, withFile)
                            snap = ZiplineEngine.snapshot()
                        }
                    }) {
                        Text(str.deleteBtn)
                    }
                },
                dismissButton = {
                    TextButton(onClick = { deleteCandidate = null }) {
                        Text(str.cancel)
                    }
                },
            )
        }
    }
}

@Composable
private fun DownloadCard(
    item: DownloadItem,
    str: MobileStrings,
    onClick: () -> Unit,
    onToggleStartPause: () -> Unit,
    onOpen: () -> Unit,
    onExport: () -> Unit,
    onDelete: () -> Unit,
) {
    val isRunning = item.status in listOf("downloading", "connecting", "queued")
    val isDone = item.status == "completed"
    val progress = (item.progressPct / 100.0).toFloat().coerceIn(0f, 1f)

    Card(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick),
        colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
        elevation = CardDefaults.cardElevation(defaultElevation = 2.dp),
    ) {
        Column(modifier = Modifier.padding(14.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = item.name.ifBlank { item.url },
                        fontWeight = FontWeight.SemiBold,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Spacer(Modifier.height(2.dp))
                    val sizeLine = if (item.size > 0) {
                        "${formatBytes(item.done)} / ${formatBytes(item.size)}"
                    } else {
                        formatBytes(item.done)
                    }
                    val etaPart = when {
                        isDone -> str.etaDone
                        item.etaSeconds > 0 -> formatDuration(item.etaSeconds)
                        else -> "—"
                    }
                    Text(
                        text = "$sizeLine • ${String.format(Locale.US, "%.0f%%", item.progressPct)} • ${formatSpeed(item.speed)} • $etaPart",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                if (!isDone) {
                    IconButton(onClick = onToggleStartPause) {
                        Icon(
                            imageVector = if (isRunning) Icons.Rounded.Pause else Icons.Rounded.PlayArrow,
                            contentDescription = null,
                        )
                    }
                } else {
                    IconButton(onClick = onOpen) {
                        Icon(Icons.Rounded.FolderOpen, contentDescription = str.openFile)
                    }
                    IconButton(onClick = onExport) {
                        Icon(Icons.Rounded.Download, contentDescription = str.exportDownloads)
                    }
                }
                IconButton(onClick = onDelete) {
                    Icon(Icons.Rounded.Delete, contentDescription = str.deleteBtn)
                }
            }

            Spacer(Modifier.height(8.dp))
            LinearProgressIndicator(
                progress = { progress },
                modifier = Modifier
                    .fillMaxWidth()
                    .height(6.dp)
                    .clip(RoundedCornerShape(4.dp)),
            )

            if (item.error.isNotBlank()) {
                Spacer(Modifier.height(6.dp))
                Text(
                    text = item.error,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.error,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }
    }
}

@Composable
private fun AddDownloadDialog(
    str: MobileStrings,
    initialUrl: String,
    initialTorrentPath: String,
    defaultConns: Int,
    onDismiss: () -> Unit,
    onAdded: () -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    var url by remember { mutableStateOf(initialUrl) }
    var torrentPath by remember { mutableStateOf(initialTorrentPath) }
    var name by remember { mutableStateOf("") }
    var conns by remember { mutableFloatStateOf(defaultConns.coerceIn(1, 32).toFloat()) }
    var probing by remember { mutableStateOf(false) }
    var probe by remember { mutableStateOf<ProbeResult?>(null) }
    var variantIdx by remember { mutableIntStateOf(0) }
    var errorMsg by remember { mutableStateOf("") }

    val torrentPicker = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.OpenDocument(),
    ) { uri: Uri? ->
        if (uri != null) {
            val localFile = copyUriToCache(context, uri)
            if (localFile != null) {
                torrentPath = localFile.absolutePath
                url = localFile.name
                probing = true
                scope.launch(Dispatchers.IO) {
                    val res = ZiplineEngine.probe(localFile.absolutePath)
                    withContext(Dispatchers.Main) {
                        probing = false
                        probe = res
                        if (res.name.isNotBlank()) name = res.name
                    }
                }
            }
        }
    }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(str.addLink) },
        text = {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                OutlinedTextField(
                    value = url,
                    onValueChange = {
                        url = it
                        torrentPath = ""
                    },
                    label = { Text(str.urlHint) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                )
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedButton(
                        onClick = {
                            if (url.isBlank()) return@OutlinedButton
                            probing = true
                            errorMsg = ""
                            scope.launch(Dispatchers.IO) {
                                val res = ZiplineEngine.probe(url)
                                withContext(Dispatchers.Main) {
                                    probing = false
                                    probe = res
                                    if (res.name.isNotBlank() && name.isBlank()) name = res.name
                                    if (res.error.isNotBlank()) errorMsg = res.error
                                }
                            }
                        },
                        enabled = !probing && url.isNotBlank(),
                    ) {
                        Text(if (probing) str.probing else str.probeBtn)
                    }
                    OutlinedButton(onClick = { torrentPicker.launch(arrayOf("*/*")) }) {
                        Icon(Icons.Rounded.AttachFile, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(str.pickTorrent)
                    }
                }
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text(str.fileNameLabel) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                )
                probe?.let { pr ->
                    if (pr.size > 0 || pr.mime.isNotBlank()) {
                        val sizeText = if (pr.size > 0) formatBytes(pr.size) else ""
                        Text(
                            text = listOf(sizeText, pr.mime).filter { it.isNotBlank() }.joinToString(" • "),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.primary,
                        )
                    }
                    if (pr.variants.isNotEmpty()) {
                        Row(
                            modifier = Modifier.horizontalScroll(rememberScrollState()),
                            horizontalArrangement = Arrangement.spacedBy(6.dp),
                        ) {
                            pr.variants.forEachIndexed { idx, v ->
                                FilterChip(
                                    selected = variantIdx == idx,
                                    onClick = { variantIdx = idx },
                                    label = { Text(v.label) },
                                )
                            }
                        }
                    }
                }
                Text(String.format(Locale.US, str.threadsFmt, conns.roundToInt()), style = MaterialTheme.typography.labelLarge)
                Slider(
                    value = conns,
                    onValueChange = { conns = it },
                    valueRange = 1f..32f,
                )
                if (errorMsg.isNotBlank()) {
                    Text(errorMsg, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                }
            }
        },
        confirmButton = {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                TextButton(onClick = {
                    scope.launch(Dispatchers.IO) {
                        val res = ZiplineEngine.addDownload(
                            url = url,
                            torrentPath = torrentPath,
                            name = name,
                            conns = conns.roundToInt(),
                            variant = variantIdx,
                            start = false,
                        )
                        withContext(Dispatchers.Main) {
                            if (res.ok) onAdded() else errorMsg = res.error
                        }
                    }
                }) {
                    Text(str.addPaused)
                }
                Button(onClick = {
                    scope.launch(Dispatchers.IO) {
                        val res = ZiplineEngine.addDownload(
                            url = url,
                            torrentPath = torrentPath,
                            name = name,
                            conns = conns.roundToInt(),
                            variant = variantIdx,
                            start = true,
                        )
                        withContext(Dispatchers.Main) {
                            if (res.ok) onAdded() else errorMsg = res.error
                        }
                    }
                }) {
                    Text(str.startNow)
                }
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) { Text(str.cancel) }
        },
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun DetailBottomSheet(
    downloadId: String,
    str: MobileStrings,
    onDismiss: () -> Unit,
) {
    var detail by remember { mutableStateOf<DownloadDetail?>(null) }

    LaunchedEffect(downloadId) {
        while (true) {
            detail = withContext(Dispatchers.IO) { ZiplineEngine.detail(downloadId) }
            delay(500L)
        }
    }

    ModalBottomSheet(onDismissRequest = onDismiss) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp, vertical = 8.dp)
                .verticalScroll(rememberScrollState()),
        ) {
            Text(detail?.item?.name ?: "...", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
            Spacer(Modifier.height(4.dp))
            Text(
                detail?.item?.url ?: "",
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(12.dp))
            Text("${str.segmentsHeader} (${detail?.segments?.size ?: 0})", fontWeight = FontWeight.SemiBold)
            Spacer(Modifier.height(6.dp))
            detail?.segments?.forEachIndexed { idx, seg ->
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    modifier = Modifier.padding(vertical = 3.dp),
                ) {
                    Text("#${idx + 1}", fontFamily = FontFamily.Monospace, fontSize = 11.sp, modifier = Modifier.width(34.dp))
                    LinearProgressIndicator(
                        progress = { seg.fraction },
                        modifier = Modifier
                            .weight(1f)
                            .height(6.dp)
                            .clip(RoundedCornerShape(3.dp)),
                    )
                    Spacer(Modifier.width(8.dp))
                    Text("${(seg.fraction * 100).roundToInt()}%", fontFamily = FontFamily.Monospace, fontSize = 11.sp)
                }
            }
            Spacer(Modifier.height(12.dp))
            Text(str.logsHeader, fontWeight = FontWeight.SemiBold)
            Spacer(Modifier.height(6.dp))
            val logs = detail?.logs.orEmpty()
            if (logs.isEmpty()) {
                Text(str.noLogs, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            } else {
                logs.takeLast(30).reversed().forEach { log ->
                    Text(
                        text = "[${log.level}] ${log.message}",
                        fontFamily = FontFamily.Monospace,
                        fontSize = 11.sp,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(vertical = 2.dp),
                    )
                }
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
private fun SettingsDialog(
    str: MobileStrings,
    initial: EngineSettings,
    onDismiss: () -> Unit,
    onSave: (EngineSettings) -> Unit,
) {
    var conns by remember { mutableFloatStateOf(initial.conns.coerceIn(1, 32).toFloat()) }
    var maxActive by remember { mutableStateOf(initial.maxActive.toString()) }
    var speedLimitOn by remember { mutableStateOf(initial.speedLimitOn) }
    var speedLimitKB by remember { mutableStateOf(initial.speedLimitKB.toString()) }
    var theme by remember { mutableStateOf(initial.theme) }
    var lang by remember { mutableStateOf(initial.lang) }
    var autoCheck by remember { mutableStateOf(initial.autoCheck) }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(str.settingsTitle) },
        text = {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Text(String.format(Locale.US, str.threadsFmt, conns.roundToInt()), fontWeight = FontWeight.Medium)
                Slider(value = conns, onValueChange = { conns = it }, valueRange = 1f..32f)

                OutlinedTextField(
                    value = maxActive,
                    onValueChange = { maxActive = it },
                    label = { Text(str.maxActiveLabel) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                )

                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(str.speedLimitOn, modifier = Modifier.weight(1f))
                    Switch(checked = speedLimitOn, onCheckedChange = { speedLimitOn = it })
                }
                if (speedLimitOn) {
                    OutlinedTextField(
                        value = speedLimitKB,
                        onValueChange = { speedLimitKB = it },
                        label = { Text(str.speedLimitKB) },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth(),
                    )
                }

                Text(str.themeLabel, fontWeight = FontWeight.Medium)
                Row(
                    modifier = Modifier.horizontalScroll(rememberScrollState()),
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    listOf("light", "dark", "ocean", "emerald", "sunset", "nord").forEach { id ->
                        FilterChip(
                            selected = theme == id,
                            onClick = { theme = id },
                            label = { Text(id.replaceFirstChar { it.uppercase() }) },
                        )
                    }
                }

                Text(str.languageLabel, fontWeight = FontWeight.Medium)
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    FilterChip(selected = lang == "ru", onClick = { lang = "ru" }, label = { Text("Русский") })
                    FilterChip(selected = lang == "en", onClick = { lang = "en" }, label = { Text("English") })
                }

                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(str.autoCheck, modifier = Modifier.weight(1f))
                    Switch(checked = autoCheck, onCheckedChange = { autoCheck = it })
                }
            }
        },
        confirmButton = {
            Button(onClick = {
                onSave(
                    initial.copy(
                        conns = conns.roundToInt(),
                        maxActive = maxActive.toIntOrNull()?.coerceIn(1, 20) ?: initial.maxActive,
                        speedLimitOn = speedLimitOn,
                        speedLimitKB = speedLimitKB.toIntOrNull()?.coerceAtLeast(16) ?: initial.speedLimitKB,
                        theme = theme,
                        lang = lang,
                        autoCheck = autoCheck,
                    ),
                )
            }) {
                Text(str.save)
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) { Text(str.cancel) }
        },
    )
}

@Composable
private fun AboutDialog(
    str: MobileStrings,
    version: String,
    initialUpdate: UpdateInfo?,
    onDismiss: () -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var upd by remember { mutableStateOf(initialUpdate) }
    var checking by remember { mutableStateOf(false) }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(str.aboutTitle) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text("VivaZipline Android v$version", fontWeight = FontWeight.Bold)
                Text("Zipline Multi-Connection Engine + Kotlin Jetpack Compose")
                HorizontalDivider()
                upd?.let { u ->
                    when {
                        u.error.isNotBlank() -> Text(u.error, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                        u.version.isNotBlank() -> {
                            Text(String.format(Locale.US, str.updateAvailFmt, u.version), color = MaterialTheme.colorScheme.primary, fontWeight = FontWeight.SemiBold)
                            if (u.page.isNotBlank()) {
                                OutlinedButton(onClick = { openExternalUrl(context, u.page) }) {
                                    Icon(Icons.Rounded.OpenInNew, contentDescription = null, modifier = Modifier.size(16.dp))
                                    Spacer(Modifier.width(6.dp))
                                    Text("GitHub Release")
                                }
                            }
                        }
                        u.checked > 0L -> Text(str.upToDate, color = MaterialTheme.colorScheme.primary)
                    }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedButton(
                        onClick = {
                            checking = true
                            scope.launch(Dispatchers.IO) {
                                val res = ZiplineEngine.checkUpdate()
                                withContext(Dispatchers.Main) {
                                    checking = false
                                    upd = res
                                }
                            }
                        },
                        enabled = !checking,
                    ) {
                        Icon(Icons.Rounded.Refresh, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(str.checkUpdates)
                    }
                    OutlinedButton(onClick = { openExternalUrl(context, "https://github.com/jusix08062004/VivaZipline") }) {
                        Text("GitHub")
                    }
                }
            }
        },
        confirmButton = {
            TextButton(onClick = onDismiss) { Text(str.close) }
        },
    )
}

private fun openExternalUrl(context: Context, url: String) {
    runCatching {
        context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)))
    }
}

private fun openDownloadedFile(context: Context, item: DownloadItem) {
    val file = File(item.dir, item.name)
    if (!file.exists()) return
    val uri = FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", file)
    val ext = file.extension.lowercase(Locale.ROOT)
    val mime = MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext) ?: "*/*"
    val intent = Intent(Intent.ACTION_VIEW).apply {
        setDataAndType(uri, mime)
        addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
    }
    runCatching { context.startActivity(Intent.createChooser(intent, item.name)) }
}

private fun exportToPublicDownloads(context: Context, item: DownloadItem): Boolean {
    val src = File(item.dir, item.name)
    if (!src.exists()) return false
    return runCatching {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            val ext = src.extension.lowercase(Locale.ROOT)
            val mime = MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext) ?: "application/octet-stream"
            val values = ContentValues().apply {
                put(MediaStore.Downloads.DISPLAY_NAME, src.name)
                put(MediaStore.Downloads.MIME_TYPE, mime)
                put(MediaStore.Downloads.RELATIVE_PATH, "${Environment.DIRECTORY_DOWNLOADS}/VivaZipline")
            }
            val uri = context.contentResolver.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, values) ?: return false
            context.contentResolver.openOutputStream(uri)?.use { out ->
                src.inputStream().use { inp -> inp.copyTo(out) }
            }
            true
        } else {
            val dstDir = File(Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS), "VivaZipline")
            dstDir.mkdirs()
            src.inputStream().use { inp ->
                FileOutputStream(File(dstDir, src.name)).use { out -> inp.copyTo(out) }
            }
            true
        }
    }.getOrDefault(false)
}

private fun copyUriToCache(context: Context, uri: Uri): File? = runCatching {
    var displayName = "picked.torrent"
    context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
        if (c.moveToFirst()) {
            val idx = c.getColumnIndex(OpenableColumns.DISPLAY_NAME)
            if (idx >= 0) displayName = c.getString(idx) ?: displayName
        }
    }
    val outFile = File(context.cacheDir, displayName)
    context.contentResolver.openInputStream(uri)?.use { inp ->
        FileOutputStream(outFile).use { out -> inp.copyTo(out) }
    }
    outFile
}.getOrNull()

private fun formatBytes(bytes: Long): String = when {
    bytes >= 1024L * 1024L * 1024L -> String.format(Locale.US, "%.2f GB", bytes / (1024.0 * 1024.0 * 1024.0))
    bytes >= 1024L * 1024L -> String.format(Locale.US, "%.2f MB", bytes / (1024.0 * 1024.0))
    bytes >= 1024L -> String.format(Locale.US, "%.1f KB", bytes / 1024.0)
    else -> "$bytes B"
}

private fun formatSpeed(bps: Double): String = when {
    bps >= 1024.0 * 1024.0 -> String.format(Locale.US, "%.2f MB/s", bps / (1024.0 * 1024.0))
    bps >= 1024.0 -> String.format(Locale.US, "%.1f KB/s", bps / 1024.0)
    else -> String.format(Locale.US, "%.0f B/s", bps)
}

private fun formatDuration(secs: Long): String {
    val h = secs / 3600
    val m = (secs % 3600) / 60
    val s = secs % 60
    return if (h > 0) String.format(Locale.US, "%d:%02d:%02d", h, m, s) else String.format(Locale.US, "%02d:%02d", m, s)
}
