package dev.vivazipline.app

import android.Manifest
import android.content.ClipData
import android.content.ClipboardManager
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
import androidx.activity.SystemBarStyle
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Archive
import androidx.compose.material.icons.rounded.AttachFile
import androidx.compose.material.icons.rounded.Brightness4
import androidx.compose.material.icons.rounded.Brightness7
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.ClearAll
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.ContentCopy
import androidx.compose.material.icons.rounded.ContentPaste
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Download
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Info
import androidx.compose.material.icons.rounded.Language
import androidx.compose.material.icons.rounded.OpenInBrowser
import androidx.compose.material.icons.rounded.OpenInNew
import androidx.compose.material.icons.rounded.Palette
import androidx.compose.material.icons.rounded.Pause
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material.icons.rounded.QrCode2
import androidx.compose.material.icons.rounded.QrCodeScanner
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.Stop
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Checkbox
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.FloatingActionButtonDefaults
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.ScrollableTabRow
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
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
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.DialogProperties
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import dev.vivazipline.engine.CloudFolderInfo
import dev.vivazipline.engine.DownloadDetail
import dev.vivazipline.engine.DownloadItem
import dev.vivazipline.engine.EngineSettings
import dev.vivazipline.engine.ProbeResult
import dev.vivazipline.engine.QrMatrix
import dev.vivazipline.engine.QueueItem
import dev.vivazipline.engine.SnapshotState
import dev.vivazipline.engine.UpdateInfo
import dev.vivazipline.engine.ZiplineEngine
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONArray
import java.io.File
import java.io.FileOutputStream
import java.net.HttpURLConnection
import java.net.URL
import java.util.Locale
import kotlin.math.roundToInt

private val themeIds = listOf("light", "dark", "ocean", "emerald", "sunset", "nord")

class MainActivity : ComponentActivity() {
    private val pendingUrl = mutableStateOf("")
    private val pendingTorrent = mutableStateOf("")

    private val notifPermissionLauncher = registerForActivityResult(
        ActivityResultContracts.RequestPermission(),
    ) { }

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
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
                incomingTorrent = pendingTorrent.value,
                onConsumeIncoming = {
                    pendingUrl.value = ""
                    pendingTorrent.value = ""
                },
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
        when (intent.action) {
            Intent.ACTION_VIEW -> {
                val data = intent.data ?: return
                val scheme = data.scheme?.lowercase(Locale.ROOT) ?: ""
                if (scheme == "content" || scheme == "file") {
                    val copied = copyUriToCache(this, data)
                    if (copied != null) {
                        pendingTorrent.value = copied.absolutePath
                        pendingUrl.value = ""
                        return
                    }
                }
                val raw = intent.dataString?.trim().orEmpty()
                if (raw.isNotEmpty()) {
                    pendingUrl.value = raw
                }
            }
            Intent.ACTION_SEND -> {
                val text = intent.getStringExtra(Intent.EXTRA_TEXT)?.trim().orEmpty()
                val extracted = extractDownloadUrlFromText(text)
                if (extracted.isNotEmpty()) {
                    pendingUrl.value = extracted
                }
            }
        }
    }
}

private enum class MainTab {
    DOWNLOADS,
    SETTINGS,
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun VivaZiplineMobileApp(
    incomingUrl: String,
    incomingTorrent: String,
    onConsumeIncoming: () -> Unit,
) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val scope = rememberCoroutineScope()

    var snap by remember { mutableStateOf(SnapshotState()) }
    var settings by remember { mutableStateOf(EngineSettings()) }
    var activeTab by remember { mutableStateOf(MainTab.DOWNLOADS) }
    var category by remember { mutableIntStateOf(0) }
    var query by remember { mutableStateOf("") }
    var showSearch by remember { mutableStateOf(false) }

    var addOpen by remember { mutableStateOf(false) }
    var addInitialUrl by remember { mutableStateOf("") }
    var addInitialName by remember { mutableStateOf("") }
    var addInitialTorrent by remember { mutableStateOf("") }
    var scannerOpen by remember { mutableStateOf(false) }

    var selectedDetailId by remember { mutableStateOf<String?>(null) }
    var deleteCandidate by remember { mutableStateOf<DownloadItem?>(null) }
    var clearConfirmOpen by remember { mutableStateOf(false) }
    var updateInfo by remember { mutableStateOf<UpdateInfo?>(null) }

    var clipboardCandidate by remember { mutableStateOf("") }
    var dismissedClipboardUrl by remember { mutableStateOf("") }
    var activeToast by remember { mutableStateOf<Toast?>(null) }

    fun showNotice(message: String, duration: Int = Toast.LENGTH_SHORT) {
        if (message.isBlank()) return
        activeToast?.cancel()
        activeToast = Toast.makeText(context, message, duration).also { it.show() }
    }

    LaunchedEffect(Unit) {
        withContext(Dispatchers.IO) {
            settings = ZiplineEngine.settings()
        }
        while (true) {
            val next = withContext(Dispatchers.IO) { ZiplineEngine.snapshot() }
            snap = next
            DownloadForegroundService.sync(context, next.activeCount, next.totalSpeed)
            delay(if (next.activeCount > 0) 350L else 1100L)
        }
    }

    LaunchedEffect(settings.autoCheck) {
        if (settings.autoCheck && updateInfo == null) {
            updateInfo = withContext(Dispatchers.IO) { ZiplineEngine.checkUpdate() }
        }
    }

    LaunchedEffect(incomingUrl, incomingTorrent) {
        if (incomingUrl.isNotBlank() || incomingTorrent.isNotBlank()) {
            addInitialUrl = incomingUrl
            addInitialTorrent = incomingTorrent
            addInitialName = ""
            addOpen = true
            activeTab = MainTab.DOWNLOADS
            onConsumeIncoming()
        }
    }

    DisposableEffect(lifecycleOwner, snap.downloads, dismissedClipboardUrl) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME) {
                val clip = readClipboardUrl(context)
                val alreadyExists = snap.downloads.any { it.url == clip }
                if (clip.isNotBlank() && clip != dismissedClipboardUrl && !alreadyExists) {
                    clipboardCandidate = clip
                }
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }

    val str = mobileStrings(settings.lang)
    val glassSpec = remember(settings.theme) { resolveGlassTheme(settings.theme) }
    val layoutDirection = if (str.rtl) LayoutDirection.Rtl else LayoutDirection.Ltr
    val activity = context as? ComponentActivity

    LaunchedEffect(glassSpec.dark) {
        activity?.enableEdgeToEdge(
            statusBarStyle = if (glassSpec.dark) {
                SystemBarStyle.dark(android.graphics.Color.TRANSPARENT)
            } else {
                SystemBarStyle.light(android.graphics.Color.TRANSPARENT, android.graphics.Color.TRANSPARENT)
            },
            navigationBarStyle = if (glassSpec.dark) {
                SystemBarStyle.dark(android.graphics.Color.TRANSPARENT)
            } else {
                SystemBarStyle.light(android.graphics.Color.TRANSPARENT, android.graphics.Color.TRANSPARENT)
            },
        )
    }

    val counts = remember(snap.downloads) {
        val all = snap.downloads.size
        val act = snap.downloads.count { it.status in listOf("downloading", "connecting", "queued") }
        val done = snap.downloads.count { it.status == "completed" }
        val queued = snap.downloads.count { it.queue.isNotBlank() }
        val tor = snap.downloads.count { it.isTorrentItem() }
        val vid = snap.downloads.count { it.isVideoItem() }
        listOf(all, act, done, queued, tor, vid)
    }

    val filtered = remember(snap.downloads, category, query) {
        snap.downloads.filter { item ->
            val catMatch = when (category) {
                1 -> item.status in listOf("downloading", "connecting", "queued")
                2 -> item.status == "completed"
                3 -> item.queue.isNotBlank()
                4 -> item.isTorrentItem()
                5 -> item.isVideoItem()
                else -> true
            }
            val q = query.trim().lowercase(Locale.ROOT)
            val qMatch = q.isEmpty() || item.name.lowercase(Locale.ROOT).contains(q) || item.url.lowercase(Locale.ROOT).contains(q)
            catMatch && qMatch
        }
    }

    fun saveSettings(next: EngineSettings, showToast: Boolean = false) {
        settings = next
        scope.launch(Dispatchers.IO) {
            ZiplineEngine.updateSettings(next)
            if (showToast) {
                withContext(Dispatchers.Main) {
                    showNotice(str.settingsSaved, Toast.LENGTH_SHORT)
                }
            }
        }
    }

    CompositionLocalProvider(
        LocalLayoutDirection provides layoutDirection,
        LocalContentColor provides glassSpec.scheme.onBackground,
    ) {
        MaterialTheme(colorScheme = glassSpec.scheme) {
            LiquidGlassBackdrop(spec = glassSpec, modifier = Modifier.fillMaxSize()) {
                Box(
                    modifier = Modifier
                        .fillMaxSize()
                        .windowInsetsPadding(WindowInsets.safeDrawing)
                        .imePadding(),
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(horizontal = 14.dp, vertical = 10.dp),
                        verticalArrangement = Arrangement.spacedBy(10.dp),
                    ) {
                        // Top Header
                        LiquidGlassSurface(
                            spec = glassSpec,
                            modifier = Modifier.fillMaxWidth(),
                            shape = RoundedCornerShape(22.dp),
                        ) {
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(horizontal = 12.dp, vertical = 8.dp),
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(8.dp),
                            ) {
                                Image(
                                    painter = painterResource(R.drawable.app_logo),
                                    contentDescription = "VivaZipline",
                                    modifier = Modifier
                                        .size(30.dp)
                                        .clip(RoundedCornerShape(8.dp)),
                                )
                                Text(
                                    text = "VivaZipline",
                                    style = MaterialTheme.typography.titleMedium,
                                    fontWeight = FontWeight.Bold,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                    modifier = Modifier.weight(1f),
                                )
                                if (snap.totalSpeed > 0.0) {
                                    Surface(
                                        shape = RoundedCornerShape(999.dp),
                                        color = MaterialTheme.colorScheme.primary.copy(alpha = 0.16f),
                                        border = BorderStroke(0.75.dp, MaterialTheme.colorScheme.primary.copy(alpha = 0.35f)),
                                    ) {
                                        Text(
                                            text = formatSpeed(snap.totalSpeed, str),
                                            style = MaterialTheme.typography.labelSmall,
                                            color = MaterialTheme.colorScheme.primary,
                                            fontWeight = FontWeight.SemiBold,
                                            modifier = Modifier.padding(horizontal = 9.dp, vertical = 4.dp),
                                        )
                                    }
                                }
                                if (activeTab == MainTab.DOWNLOADS) {
                                    IconButton(
                                        onClick = { scannerOpen = true },
                                        modifier = Modifier.size(36.dp),
                                    ) {
                                        Icon(Icons.Rounded.QrCodeScanner, contentDescription = str.scanQrTitle, modifier = Modifier.size(20.dp))
                                    }
                                    IconButton(
                                        onClick = { showSearch = !showSearch },
                                        modifier = Modifier.size(36.dp),
                                    ) {
                                        Icon(Icons.Rounded.Search, contentDescription = str.searchHint, modifier = Modifier.size(20.dp))
                                    }
                                    if (snap.activeCount > 0) {
                                        IconButton(
                                            onClick = { scope.launch(Dispatchers.IO) { ZiplineEngine.pauseAll() } },
                                            modifier = Modifier.size(36.dp),
                                        ) {
                                            Icon(Icons.Rounded.Pause, contentDescription = str.pauseAll, modifier = Modifier.size(20.dp))
                                        }
                                    } else if (snap.downloads.any { it.status == "paused" || it.status == "error" }) {
                                        IconButton(
                                            onClick = { scope.launch(Dispatchers.IO) { ZiplineEngine.resumeAll() } },
                                            modifier = Modifier.size(36.dp),
                                        ) {
                                            Icon(Icons.Rounded.PlayArrow, contentDescription = str.resumeAll, modifier = Modifier.size(20.dp))
                                        }
                                    }
                                    if (snap.doneCount > 0) {
                                        IconButton(
                                            onClick = {
                                                scope.launch(Dispatchers.IO) {
                                                    val n = ZiplineEngine.clearCompleted()
                                                    withContext(Dispatchers.Main) {
                                                        if (n > 0) showNotice("${str.clearCompleted} ($n)")
                                                    }
                                                }
                                            },
                                            modifier = Modifier.size(36.dp),
                                        ) {
                                            Icon(Icons.Rounded.ClearAll, contentDescription = str.clearCompleted, modifier = Modifier.size(20.dp))
                                        }
                                    }
                                }
                                IconButton(
                                    onClick = {
                                        val idx = themeIds.indexOf(settings.theme).let { if (it < 0) 0 else it }
                                        val nextTheme = themeIds[(idx + 1) % themeIds.size]
                                        saveSettings(settings.copy(theme = nextTheme))
                                    },
                                    modifier = Modifier.size(36.dp),
                                ) {
                                    Icon(
                                        if (glassSpec.dark) Icons.Rounded.Brightness7 else Icons.Rounded.Brightness4,
                                        contentDescription = str.themeLabel,
                                        modifier = Modifier.size(20.dp),
                                    )
                                }
                            }
                        }

                        // Clipboard quick-capture glass banner
                        AnimatedVisibility(visible = clipboardCandidate.isNotBlank() && activeTab != MainTab.SETTINGS) {
                            LiquidGlassSurface(
                                spec = glassSpec,
                                modifier = Modifier.fillMaxWidth(),
                                shape = RoundedCornerShape(18.dp),
                            ) {
                                Row(
                                    modifier = Modifier
                                        .fillMaxWidth()
                                        .padding(horizontal = 12.dp, vertical = 8.dp),
                                    verticalAlignment = Alignment.CenterVertically,
                                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                                ) {
                                    Icon(
                                        Icons.Rounded.ContentPaste,
                                        contentDescription = null,
                                        tint = MaterialTheme.colorScheme.primary,
                                        modifier = Modifier.size(18.dp),
                                    )
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text(
                                            text = str.clipboardTitle,
                                            style = MaterialTheme.typography.labelSmall,
                                            fontWeight = FontWeight.SemiBold,
                                            color = MaterialTheme.colorScheme.primary,
                                        )
                                        Text(
                                            text = clipboardCandidate,
                                            style = MaterialTheme.typography.bodySmall,
                                            maxLines = 1,
                                            overflow = TextOverflow.Ellipsis,
                                        )
                                    }
                                    TextButton(
                                        onClick = {
                                            addInitialUrl = clipboardCandidate
                                            addInitialTorrent = ""
                                            addInitialName = ""
                                            addOpen = true
                                            dismissedClipboardUrl = clipboardCandidate
                                            clipboardCandidate = ""
                                        },
                                        contentPadding = PaddingValues(horizontal = 8.dp, vertical = 4.dp),
                                    ) {
                                        Text(str.clipboardDownload, fontWeight = FontWeight.SemiBold)
                                    }
                                    IconButton(
                                        onClick = {
                                            dismissedClipboardUrl = clipboardCandidate
                                            clipboardCandidate = ""
                                        },
                                        modifier = Modifier.size(28.dp),
                                    ) {
                                        Icon(Icons.Rounded.Close, contentDescription = null, modifier = Modifier.size(16.dp))
                                    }
                                }
                            }
                        }

                        // Main Tab Body
                        Box(
                            modifier = Modifier
                                .fillMaxWidth()
                                .weight(1f),
                        ) {
                            when (activeTab) {
                                MainTab.DOWNLOADS -> DownloadsTabContent(
                                    spec = glassSpec,
                                    str = str,
                                    showSearch = showSearch,
                                    query = query,
                                    onQueryChange = { query = it },
                                    category = category,
                                    counts = counts,
                                    queues = snap.queues,
                                    onCategoryChange = { category = it },
                                    onQueueToggle = { q ->
                                        scope.launch(Dispatchers.IO) {
                                            if (q.running) ZiplineEngine.stopQueue(q.id) else ZiplineEngine.startQueue(q.id)
                                        }
                                    },
                                    onClearHistoryClick = { clearConfirmOpen = true },
                                    onAddClick = {
                                        addInitialUrl = ""
                                        addInitialTorrent = ""
                                        addInitialName = ""
                                        addOpen = true
                                    },
                                    downloads = filtered,
                                    onCardClick = { selectedDetailId = it.id },
                                    onToggleAction = { item ->
                                        scope.launch(Dispatchers.IO) {
                                            if (item.status == "completed") {
                                                withContext(Dispatchers.Main) { openDownloadedFile(context, item) }
                                            } else if (item.status in listOf("downloading", "connecting", "queued")) {
                                                ZiplineEngine.pause(item.id)
                                            } else {
                                                ZiplineEngine.start(item.id)
                                            }
                                        }
                                    },
                                    onDeleteClick = { deleteCandidate = it },
                                )

                                MainTab.SETTINGS -> SettingsTabContent(
                                    spec = glassSpec,
                                    str = str,
                                    settings = settings,
                                    version = snap.version,
                                    initialUpdate = updateInfo,
                                    onSaveSettings = { next, showToast -> saveSettings(next, showToast = showToast) },
                                    onUpdateInfo = { updateInfo = it },
                                )
                            }
                        }

                        // Floating Bottom Navigation Pill
                        LiquidGlassSurface(
                            spec = glassSpec,
                            modifier = Modifier.fillMaxWidth(),
                            shape = RoundedCornerShape(24.dp),
                        ) {
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(horizontal = 8.dp, vertical = 6.dp),
                                horizontalArrangement = Arrangement.spacedBy(6.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                BottomNavPillItem(
                                    selected = activeTab == MainTab.DOWNLOADS,
                                    icon = Icons.Rounded.Download,
                                    label = str.navDownloads,
                                    onClick = { activeTab = MainTab.DOWNLOADS },
                                    modifier = Modifier.weight(1f),
                                )
                                BottomNavPillItem(
                                    selected = activeTab == MainTab.SETTINGS,
                                    icon = Icons.Rounded.Settings,
                                    label = str.navSettings,
                                    onClick = { activeTab = MainTab.SETTINGS },
                                    modifier = Modifier.weight(1f),
                                )
                            }
                        }
                    }

                    // Floating Add FAB anchored cleanly above bottom bar on Downloads tab
                    if (activeTab == MainTab.DOWNLOADS) {
                        FloatingActionButton(
                            onClick = {
                                addInitialUrl = ""
                                addInitialTorrent = ""
                                addInitialName = ""
                                addOpen = true
                            },
                            modifier = Modifier
                                .align(Alignment.BottomEnd)
                                .padding(end = 22.dp, bottom = 78.dp),
                            shape = RoundedCornerShape(18.dp),
                            containerColor = MaterialTheme.colorScheme.primary,
                            contentColor = MaterialTheme.colorScheme.onPrimary,
                            elevation = FloatingActionButtonDefaults.elevation(defaultElevation = 4.dp),
                        ) {
                            Icon(Icons.Rounded.Add, contentDescription = str.addLink)
                        }
                    }
                }
            }

            if (addOpen) {
                AddDownloadDialog(
                    str = str,
                    initialUrl = addInitialUrl,
                    initialName = addInitialName,
                    initialTorrent = addInitialTorrent,
                    defaultConns = settings.conns.coerceIn(1, 32),
                    queues = snap.queues,
                    onScanQr = { scannerOpen = true },
                    onDismiss = { addOpen = false },
                    onSubmit = { url, torrent, name, queueId, conns, variant, startNow, selectFiles, seq, ends, isCloudFolder ->
                        scope.launch(Dispatchers.IO) {
                            val res = ZiplineEngine.addDownload(
                                url = url,
                                torrentPath = torrent,
                                name = name,
                                queueId = queueId,
                                conns = conns,
                                variant = variant,
                                start = startNow,
                                selectFiles = selectFiles,
                                seq = seq,
                                ends = ends,
                                isCloudFolder = isCloudFolder,
                            )
                            withContext(Dispatchers.Main) {
                                if (!res.ok && res.error.isNotBlank()) {
                                    showNotice(res.error, Toast.LENGTH_LONG)
                                } else {
                                    addOpen = false
                                    activeTab = MainTab.DOWNLOADS
                                }
                            }
                        }
                    },
                )
            }

            if (scannerOpen) {
                QrScannerDialog(
                    str = str,
                    onDismiss = { scannerOpen = false },
                    onScanned = { scanned ->
                        scannerOpen = false
                        val trimmed = scanned.trim()
                        if (trimmed.isNotBlank()) {
                            addInitialUrl = trimmed
                            addInitialName = ""
                            addInitialTorrent = ""
                            addOpen = true
                        }
                    },
                )
            }

            if (clearConfirmOpen) {
                var withFiles by remember { mutableStateOf(false) }
                AlertDialog(
                    onDismissRequest = { clearConfirmOpen = false },
                    title = { Text(str.clearHistoryConfirm) },
                    text = {
                        Row(
                            verticalAlignment = Alignment.CenterVertically,
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { withFiles = !withFiles },
                        ) {
                            Checkbox(checked = withFiles, onCheckedChange = { withFiles = it })
                            Text(str.deleteWithFile, modifier = Modifier.weight(1f))
                        }
                    },
                    confirmButton = {
                        Button(
                            onClick = {
                                clearConfirmOpen = false
                                selectedDetailId = null
                                scope.launch(Dispatchers.IO) { ZiplineEngine.clearHistory(withFiles) }
                            },
                        ) {
                            Text(str.clearHistory)
                        }
                    },
                    dismissButton = {
                        TextButton(onClick = { clearConfirmOpen = false }) { Text(str.cancel) }
                    },
                )
            }

            selectedDetailId?.let { id ->
                DetailBottomSheet(
                    spec = glassSpec,
                    str = str,
                    downloadId = id,
                    onCopyToast = { msg -> showNotice(msg, Toast.LENGTH_SHORT) },
                    onDismiss = { selectedDetailId = null },
                )
            }

            deleteCandidate?.let { candidate ->
                var withFile by remember { mutableStateOf(false) }
                AlertDialog(
                    onDismissRequest = { deleteCandidate = null },
                    title = { Text(str.deleteTitle) },
                    text = {
                        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text(candidate.name, fontWeight = FontWeight.Medium)
                            Row(
                                verticalAlignment = Alignment.CenterVertically,
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .clickable { withFile = !withFile },
                            ) {
                                Checkbox(checked = withFile, onCheckedChange = { withFile = it })
                                Text(str.deleteWithFile, modifier = Modifier.weight(1f))
                            }
                        }
                    },
                    confirmButton = {
                        Button(
                            onClick = {
                                val delId = candidate.id
                                deleteCandidate = null
                                scope.launch(Dispatchers.IO) { ZiplineEngine.delete(delId, withFile) }
                            },
                        ) {
                            Text(str.deleteBtn)
                        }
                    },
                    dismissButton = {
                        TextButton(onClick = { deleteCandidate = null }) { Text(str.cancel) }
                    },
                )
            }
        }
    }
}

@Composable
private fun BottomNavPillItem(
    selected: Boolean,
    icon: ImageVector,
    label: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val bg = if (selected) MaterialTheme.colorScheme.primary.copy(alpha = 0.16f) else Color.Transparent
    val fg = if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant
    Surface(
        onClick = onClick,
        modifier = modifier.height(44.dp),
        shape = RoundedCornerShape(18.dp),
        color = bg,
        border = if (selected) BorderStroke(0.75.dp, MaterialTheme.colorScheme.primary.copy(alpha = 0.35f)) else null,
    ) {
        Row(
            modifier = Modifier
                .fillMaxSize()
                .padding(horizontal = 8.dp),
            horizontalArrangement = Arrangement.Center,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(icon, contentDescription = null, tint = fg, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(6.dp))
            Text(
                text = label,
                style = MaterialTheme.typography.labelMedium,
                fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium,
                color = fg,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

@Composable
private fun DownloadsTabContent(
    spec: GlassThemeSpec,
    str: MobileStrings,
    showSearch: Boolean,
    query: String,
    onQueryChange: (String) -> Unit,
    category: Int,
    counts: List<Int>,
    queues: List<QueueItem>,
    onCategoryChange: (Int) -> Unit,
    onQueueToggle: (QueueItem) -> Unit,
    onClearHistoryClick: () -> Unit,
    downloads: List<DownloadItem>,
    onAddClick: () -> Unit,
    onCardClick: (DownloadItem) -> Unit,
    onToggleAction: (DownloadItem) -> Unit,
    onDeleteClick: (DownloadItem) -> Unit,
) {
    val cats = listOf(str.all, str.active, str.completed, str.queuesLabel, str.torrents, str.video)

    Column(
        modifier = Modifier.fillMaxSize(),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        AnimatedVisibility(visible = showSearch) {
            LiquidGlassSurface(
                spec = spec,
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(18.dp),
            ) {
                OutlinedTextField(
                    value = query,
                    onValueChange = onQueryChange,
                    placeholder = { Text(str.searchHint) },
                    singleLine = true,
                    shape = RoundedCornerShape(18.dp),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = Color.Transparent,
                        unfocusedBorderColor = Color.Transparent,
                        focusedContainerColor = Color.Transparent,
                        unfocusedContainerColor = Color.Transparent,
                        focusedTextColor = MaterialTheme.colorScheme.onSurface,
                        unfocusedTextColor = MaterialTheme.colorScheme.onSurface,
                        focusedPlaceholderColor = MaterialTheme.colorScheme.onSurfaceVariant,
                        unfocusedPlaceholderColor = MaterialTheme.colorScheme.onSurfaceVariant,
                        focusedLeadingIconColor = MaterialTheme.colorScheme.primary,
                        unfocusedLeadingIconColor = MaterialTheme.colorScheme.onSurfaceVariant,
                        focusedTrailingIconColor = MaterialTheme.colorScheme.onSurfaceVariant,
                        unfocusedTrailingIconColor = MaterialTheme.colorScheme.onSurfaceVariant,
                    ),
                    leadingIcon = { Icon(Icons.Rounded.Search, contentDescription = null) },
                    trailingIcon = {
                        if (query.isNotEmpty()) {
                            IconButton(onClick = { onQueryChange("") }) {
                                Icon(Icons.Rounded.Close, contentDescription = null)
                            }
                        }
                    },
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        }

        Row(
            modifier = Modifier
                .fillMaxWidth()
                .horizontalScroll(rememberScrollState()),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            cats.forEachIndexed { idx, label ->
                val count = counts.getOrElse(idx) { 0 }
                val selected = category == idx
                FilterChip(
                    selected = selected,
                    onClick = { onCategoryChange(idx) },
                    shape = RoundedCornerShape(14.dp),
                    colors = FilterChipDefaults.filterChipColors(
                        containerColor = spec.glassFillTop.copy(alpha = 0.55f),
                        labelColor = MaterialTheme.colorScheme.onSurface,
                        iconColor = MaterialTheme.colorScheme.onSurfaceVariant,
                        selectedContainerColor = MaterialTheme.colorScheme.primary.copy(alpha = 0.22f),
                        selectedLabelColor = MaterialTheme.colorScheme.primary,
                        selectedLeadingIconColor = MaterialTheme.colorScheme.primary,
                    ),
                    border = FilterChipDefaults.filterChipBorder(
                        enabled = true,
                        selected = selected,
                        borderColor = spec.scheme.outline,
                        selectedBorderColor = MaterialTheme.colorScheme.primary,
                    ),
                    label = {
                        Text(
                            text = if (count > 0) "$label ($count)" else label,
                            fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Medium,
                        )
                    },
                )
            }
            if (downloads.isNotEmpty()) {
                IconButton(
                    onClick = onClearHistoryClick,
                    modifier = Modifier.size(34.dp),
                ) {
                    Icon(
                        Icons.Rounded.Delete,
                        contentDescription = str.clearHistory,
                        tint = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.size(18.dp),
                    )
                }
            }
        }

        if (category == 3 && queues.isNotEmpty()) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                queues.forEach { q ->
                    OutlinedButton(
                        onClick = { onQueueToggle(q) },
                        shape = RoundedCornerShape(12.dp),
                        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 4.dp),
                    ) {
                        Icon(
                            if (q.running) Icons.Rounded.Stop else Icons.Rounded.PlayArrow,
                            contentDescription = null,
                            modifier = Modifier.size(15.dp),
                        )
                        Spacer(Modifier.width(4.dp))
                        Text("${q.name} (${q.count})", fontSize = 12.sp)
                    }
                }
            }
        }

        if (downloads.isEmpty()) {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .weight(1f),
                contentAlignment = Alignment.Center,
            ) {
                LiquidGlassSurface(
                    spec = spec,
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 8.dp),
                    shape = RoundedCornerShape(26.dp),
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 24.dp, vertical = 28.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.spacedBy(12.dp),
                    ) {
                        Image(
                            painter = painterResource(R.drawable.app_logo),
                            contentDescription = "VivaZipline",
                            modifier = Modifier
                                .size(64.dp)
                                .clip(RoundedCornerShape(16.dp)),
                        )
                        Text(
                            text = str.emptyTitle,
                            style = MaterialTheme.typography.titleMedium,
                            fontWeight = FontWeight.Bold,
                            textAlign = TextAlign.Center,
                        )
                        Text(
                            text = str.emptySub,
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            textAlign = TextAlign.Center,
                        )
                        Text(
                            text = str.browserExternalTip,
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            textAlign = TextAlign.Center,
                        )
                        Button(
                            onClick = onAddClick,
                            shape = RoundedCornerShape(14.dp),
                            contentPadding = PaddingValues(horizontal = 20.dp, vertical = 10.dp),
                        ) {
                            Icon(Icons.Rounded.Add, contentDescription = null, modifier = Modifier.size(18.dp))
                            Spacer(Modifier.width(6.dp))
                            Text(str.addLink)
                        }
                    }
                }
            }
        } else {
            LazyColumn(
                modifier = Modifier
                    .fillMaxWidth()
                    .weight(1f),
                verticalArrangement = Arrangement.spacedBy(10.dp),
                contentPadding = PaddingValues(bottom = 84.dp),
            ) {
                items(downloads, key = { it.id }) { item ->
                    DownloadCard(
                        spec = spec,
                        str = str,
                        item = item,
                        onClick = { onCardClick(item) },
                        onToggleAction = { onToggleAction(item) },
                        onDelete = { onDeleteClick(item) },
                    )
                }
            }
        }
    }
}

@Composable
private fun DownloadCard(
    spec: GlassThemeSpec,
    str: MobileStrings,
    item: DownloadItem,
    onClick: () -> Unit,
    onToggleAction: () -> Unit,
    onDelete: () -> Unit,
) {
    val active = item.status in listOf("downloading", "connecting", "queued")
    val done = item.status == "completed"
    val accentColor = when (item.status) {
        "completed" -> Color(0xFF10B981)
        "error" -> MaterialTheme.colorScheme.error
        "downloading", "connecting" -> MaterialTheme.colorScheme.primary
        else -> MaterialTheme.colorScheme.onSurfaceVariant
    }
    val pct = (item.progressPct / 100.0).toFloat().coerceIn(0f, 1f)
    val pctLabel = String.format(Locale.US, "%.1f%%", item.progressPct.coerceIn(0.0, 100.0))

    val isTorrent = item.isTorrentItem()
    val isStream = item.isStreamItem()
    val extBadge = remember(item.name, isTorrent, isStream) {
        when {
            isTorrent -> "TOR"
            isStream -> "HLS"
            else -> item.name.substringAfterLast('.', "").uppercase(Locale.ROOT)
                .takeIf { it.isNotBlank() && it.length <= 5 } ?: "FILE"
        }
    }

    LiquidGlassSurface(
        spec = spec,
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick),
        shape = RoundedCornerShape(20.dp),
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 14.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Surface(
                    shape = RoundedCornerShape(12.dp),
                    color = accentColor.copy(alpha = 0.14f),
                    border = BorderStroke(0.75.dp, accentColor.copy(alpha = 0.35f)),
                    modifier = Modifier.size(width = 44.dp, height = 40.dp),
                ) {
                    Box(contentAlignment = Alignment.Center) {
                        Text(
                            text = extBadge,
                            style = MaterialTheme.typography.labelSmall,
                            fontWeight = FontWeight.Bold,
                            color = accentColor,
                            maxLines = 1,
                        )
                    }
                }

                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = item.name.ifBlank { item.url },
                        fontWeight = FontWeight.SemiBold,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Spacer(Modifier.height(2.dp))
                    val tv = item.torrent
                    val statusLabel = when {
                        tv != null && tv.checking -> String.format(Locale.US, str.torRechecking, tv.checkPct)
                        done && tv != null && tv.seeding -> str.torSeeding
                        else -> localizedStatus(item.status, str)
                    }
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                    ) {
                        Text(
                            text = statusLabel,
                            style = MaterialTheme.typography.labelSmall,
                            color = accentColor,
                            fontWeight = FontWeight.SemiBold,
                        )
                        Text(
                            text = "•",
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        Text(
                            text = pctLabel,
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        if (tv != null && (tv.peers > 0 || tv.seeding)) {
                            Text(
                                text = "• ${String.format(Locale.US, str.torPeersFmt, tv.peers)}",
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                            )
                        }
                    }
                }

                Row(verticalAlignment = Alignment.CenterVertically) {
                    IconButton(onClick = onToggleAction, modifier = Modifier.size(36.dp)) {
                        Icon(
                            imageVector = when {
                                done -> Icons.Rounded.FolderOpen
                                active -> Icons.Rounded.Pause
                                else -> Icons.Rounded.PlayArrow
                            },
                            contentDescription = null,
                            tint = accentColor,
                            modifier = Modifier.size(20.dp),
                        )
                    }
                    IconButton(onClick = onDelete, modifier = Modifier.size(36.dp)) {
                        Icon(
                            Icons.Rounded.Delete,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.size(19.dp),
                        )
                    }
                }
            }

            LinearProgressIndicator(
                progress = { pct },
                modifier = Modifier
                    .fillMaxWidth()
                    .height(6.dp)
                    .clip(RoundedCornerShape(3.dp)),
                color = accentColor,
                trackColor = accentColor.copy(alpha = 0.16f),
            )

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                val sizeText = if (item.size > 0) {
                    "${formatBytes(item.done, str)} / ${formatBytes(item.size, str)}"
                } else {
                    formatBytes(item.done, str)
                }
                Text(
                    text = sizeText,
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                val tv = item.torrent
                val rightMeta = when {
                    done && tv != null && (tv.seeding || tv.up > 0 || tv.ratio > 0) -> {
                        val upText = if (tv.up > 0) "↑ ${formatSpeed(tv.up, str)}" else "↑ —"
                        "$upText • ${str.torRatioLabel} ${String.format(Locale.US, "%.2f", tv.ratio)}"
                    }
                    done -> str.etaDone
                    active && (item.speed > 0 || (tv != null && tv.up > 0)) -> {
                        val dl = if (item.speed > 0) formatSpeed(item.speed, str) else "—"
                        val up = if (tv != null && tv.up > 0) " • ↑ ${formatSpeed(tv.up, str)}" else ""
                        val eta = if (item.etaSeconds > 0) " • ${formatDuration(item.etaSeconds)}" else ""
                        "$dl$up$eta"
                    }
                    item.error.isNotBlank() -> item.error
                    else -> ""
                }
                if (rightMeta.isNotEmpty()) {
                    Text(
                        text = rightMeta,
                        style = MaterialTheme.typography.labelSmall,
                        color = if (item.status == "error") MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun SettingsTabContent(
    spec: GlassThemeSpec,
    str: MobileStrings,
    settings: EngineSettings,
    version: String,
    initialUpdate: UpdateInfo?,
    onSaveSettings: (EngineSettings, Boolean) -> Unit,
    onUpdateInfo: (UpdateInfo) -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    var conns by remember(settings.conns) { mutableFloatStateOf(settings.conns.toFloat().coerceIn(1f, 32f)) }
    var maxActive by remember(settings.maxActive) { mutableStateOf(settings.maxActive.toString()) }
    var speedLimitOn by remember(settings.speedLimitOn) { mutableStateOf(settings.speedLimitOn) }
    var speedLimitKB by remember(settings.speedLimitKB) { mutableStateOf(settings.speedLimitKB.toString()) }
    var autoCheck by remember(settings.autoCheck) { mutableStateOf(settings.autoCheck) }
    var categoryFolders by remember(settings.categoryFolders) { mutableStateOf(settings.categoryFolders) }
    var unpackOn by remember(settings.unpackOn) { mutableStateOf(settings.unpackOn) }
    var torMaxPeers by remember(settings.torMaxPeers) { mutableStateOf(settings.torMaxPeers.coerceAtLeast(10).toString()) }
    var torUpKB by remember(settings.torUpKB) { mutableStateOf(settings.torUpKB.toString()) }
    var torStopRatio by remember(settings.torStopRatio) { mutableStateOf(if (settings.torStopRatio > 0) String.format(Locale.US, "%.2f", settings.torStopRatio) else "0") }
    var torDHT by remember(settings.torNoDHT) { mutableStateOf(!settings.torNoDHT) }

    var upd by remember(initialUpdate) { mutableStateOf(initialUpdate) }
    var checking by remember { mutableStateOf(false) }
    var themeSheetOpen by remember { mutableStateOf(false) }
    var langSheetOpen by remember { mutableStateOf(false) }
    var changelogSheetOpen by remember { mutableStateOf(false) }
    var langQuery by remember { mutableStateOf("") }

    val themeSwatches = listOf(
        Triple("light", str.themeLight, Color(0xFF1447E6)),
        Triple("dark", str.themeDark, Color(0xFF2B7FFF)),
        Triple("ocean", str.themeOcean, Color(0xFF0284C7)),
        Triple("emerald", str.themeEmerald, Color(0xFF10B981)),
        Triple("sunset", str.themeSunset, Color(0xFFF97316)),
        Triple("nord", str.themeNord, Color(0xFF88C0D0)),
    )
    val currentTheme = themeSwatches.firstOrNull { it.first == settings.theme } ?: themeSwatches.first()
    val currentLang = supportedLanguages.firstOrNull { it.code == settings.lang } ?: supportedLanguages.first()

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        // Appearance & Language Selector Card
        LiquidGlassSurface(
            spec = spec,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(22.dp),
        ) {
            Column(modifier = Modifier.fillMaxWidth()) {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable { themeSheetOpen = true }
                        .padding(horizontal = 16.dp, vertical = 14.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Surface(
                        shape = RoundedCornerShape(12.dp),
                        color = MaterialTheme.colorScheme.primary.copy(alpha = 0.14f),
                        modifier = Modifier.size(38.dp),
                    ) {
                        Box(contentAlignment = Alignment.Center) {
                            Icon(Icons.Rounded.Palette, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(20.dp))
                        }
                    }
                    Column(modifier = Modifier.weight(1f)) {
                        Text(str.themeLabel, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                        Text(currentTheme.second, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    Surface(
                        shape = RoundedCornerShape(10.dp),
                        color = spec.scheme.surfaceVariant,
                        border = BorderStroke(1.dp, spec.scheme.outline),
                    ) {
                        Row(
                            modifier = Modifier.padding(horizontal = 10.dp, vertical = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(6.dp),
                        ) {
                            Box(
                                modifier = Modifier
                                    .size(10.dp)
                                    .clip(CircleShape)
                                    .background(currentTheme.third),
                            )
                            Text(currentTheme.second, style = MaterialTheme.typography.labelMedium, fontWeight = FontWeight.Medium)
                            Icon(Icons.Rounded.ExpandMore, contentDescription = null, modifier = Modifier.size(16.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                    }
                }

                HorizontalDivider(
                    modifier = Modifier.padding(horizontal = 16.dp),
                    color = spec.scheme.outlineVariant,
                )

                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clickable {
                            langQuery = ""
                            langSheetOpen = true
                        }
                        .padding(horizontal = 16.dp, vertical = 14.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Surface(
                        shape = RoundedCornerShape(12.dp),
                        color = MaterialTheme.colorScheme.primary.copy(alpha = 0.14f),
                        modifier = Modifier.size(38.dp),
                    ) {
                        Box(contentAlignment = Alignment.Center) {
                            Icon(Icons.Rounded.Language, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(20.dp))
                        }
                    }
                    Column(modifier = Modifier.weight(1f)) {
                        Text(str.languageLabel, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                        Text(currentLang.nativeName, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    Surface(
                        shape = RoundedCornerShape(10.dp),
                        color = spec.scheme.surfaceVariant,
                        border = BorderStroke(1.dp, spec.scheme.outline),
                    ) {
                        Row(
                            modifier = Modifier.padding(horizontal = 8.dp, vertical = 5.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(6.dp),
                        ) {
                            LanguageFlag(currentLang.code)
                            Text(
                                currentLang.code.uppercase(Locale.ROOT),
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.primary,
                                fontWeight = FontWeight.Bold,
                            )
                            Icon(Icons.Rounded.ExpandMore, contentDescription = null, modifier = Modifier.size(16.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                    }
                }
            }
        }

        if (themeSheetOpen) {
            ModalBottomSheet(
                onDismissRequest = { themeSheetOpen = false },
                containerColor = spec.scheme.surface,
            ) {
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 16.dp)
                        .padding(bottom = 24.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Text(str.themeLabel, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        themeSwatches.chunked(2).forEach { pair ->
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.spacedBy(10.dp),
                            ) {
                                pair.forEach { (id, title, dot) ->
                                    val previewSpec = remember(id) { resolveGlassTheme(id) }
                                    val selected = settings.theme == id
                                    Surface(
                                        modifier = Modifier
                                            .weight(1f)
                                            .clip(RoundedCornerShape(16.dp))
                                            .clickable {
                                                onSaveSettings(settings.copy(theme = id), false)
                                                themeSheetOpen = false
                                            },
                                        shape = RoundedCornerShape(16.dp),
                                        color = previewSpec.scheme.surface,
                                        border = BorderStroke(
                                            width = if (selected) 2.dp else 1.dp,
                                            color = if (selected) dot else previewSpec.scheme.outline,
                                        ),
                                    ) {
                                        Column(
                                            modifier = Modifier.padding(12.dp),
                                            verticalArrangement = Arrangement.spacedBy(8.dp),
                                        ) {
                                            Row(
                                                modifier = Modifier.fillMaxWidth(),
                                                horizontalArrangement = Arrangement.SpaceBetween,
                                                verticalAlignment = Alignment.CenterVertically,
                                            ) {
                                                Row(
                                                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                                                    verticalAlignment = Alignment.CenterVertically,
                                                ) {
                                                    Box(
                                                        modifier = Modifier
                                                            .size(14.dp)
                                                            .clip(CircleShape)
                                                            .background(dot),
                                                    )
                                                    Box(
                                                        modifier = Modifier
                                                            .width(28.dp)
                                                            .height(6.dp)
                                                            .clip(RoundedCornerShape(3.dp))
                                                            .background(previewSpec.scheme.surfaceVariant),
                                                    )
                                                }
                                                if (selected) {
                                                    Icon(Icons.Rounded.Check, contentDescription = null, tint = dot, modifier = Modifier.size(18.dp))
                                                }
                                            }
                                            Text(
                                                text = title,
                                                style = MaterialTheme.typography.labelLarge,
                                                fontWeight = FontWeight.SemiBold,
                                                color = previewSpec.scheme.onSurface,
                                                maxLines = 1,
                                                overflow = TextOverflow.Ellipsis,
                                            )
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }

        if (langSheetOpen) {
            val filteredLangs = remember(langQuery) {
                val q = langQuery.trim().lowercase(Locale.ROOT)
                if (q.isEmpty()) supportedLanguages
                else supportedLanguages.filter {
                    it.nativeName.lowercase(Locale.ROOT).contains(q) || it.code.lowercase(Locale.ROOT).contains(q)
                }
            }
            ModalBottomSheet(
                onDismissRequest = { langSheetOpen = false },
                containerColor = spec.scheme.surface,
            ) {
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 16.dp)
                        .padding(bottom = 20.dp),
                    verticalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    Text(str.languageLabel, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                    OutlinedTextField(
                        value = langQuery,
                        onValueChange = { langQuery = it },
                        placeholder = { Text(str.searchLanguageHint) },
                        leadingIcon = { Icon(Icons.Rounded.Search, contentDescription = null) },
                        singleLine = true,
                        shape = RoundedCornerShape(14.dp),
                        modifier = Modifier.fillMaxWidth(),
                    )
                    LazyColumn(
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(340.dp),
                    ) {
                        items(filteredLangs, key = { it.code }) { option ->
                            val selected = settings.lang == option.code
                            Row(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .clip(RoundedCornerShape(12.dp))
                                    .background(if (selected) MaterialTheme.colorScheme.primary.copy(alpha = 0.12f) else Color.Transparent)
                                    .clickable {
                                        onSaveSettings(settings.copy(lang = option.code), false)
                                        langSheetOpen = false
                                    }
                                    .padding(horizontal = 12.dp, vertical = 12.dp),
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(10.dp),
                            ) {
                                LanguageFlag(option.code)
                                Text(
                                    text = option.nativeName,
                                    style = MaterialTheme.typography.bodyMedium,
                                    fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal,
                                    color = if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface,
                                    modifier = Modifier.weight(1f),
                                )
                                Text(
                                    text = option.code.uppercase(Locale.ROOT),
                                    style = MaterialTheme.typography.labelSmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                                if (selected) {
                                    Icon(Icons.Rounded.Check, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(18.dp))
                                }
                            }
                            HorizontalDivider(color = spec.scheme.outlineVariant)
                        }
                    }
                }
            }
        }

        // Engine Parameters Card
        LiquidGlassSurface(
            spec = spec,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(22.dp),
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                Text(str.settingsTitle, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)

                Column {
                    Text(
                        text = String.format(Locale.US, str.threadsFmt, conns.roundToInt()),
                        style = MaterialTheme.typography.bodyMedium,
                        fontWeight = FontWeight.Medium,
                    )
                    Slider(
                        value = conns,
                        onValueChange = { conns = it },
                        valueRange = 1f..32f,
                        steps = 30,
                    )
                }

                OutlinedTextField(
                    value = maxActive,
                    onValueChange = { v -> maxActive = v.filter { it.isDigit() } },
                    label = { Text(str.maxActiveLabel) },
                    singleLine = true,
                    shape = RoundedCornerShape(14.dp),
                    modifier = Modifier.fillMaxWidth(),
                )

                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(str.speedLimitOn, modifier = Modifier.weight(1f))
                    Switch(checked = speedLimitOn, onCheckedChange = { speedLimitOn = it })
                }

                AnimatedVisibility(visible = speedLimitOn) {
                    OutlinedTextField(
                        value = speedLimitKB,
                        onValueChange = { v -> speedLimitKB = v.filter { it.isDigit() } },
                        label = { Text(str.speedLimitKB) },
                        singleLine = true,
                        shape = RoundedCornerShape(14.dp),
                        modifier = Modifier.fillMaxWidth(),
                    )
                }

                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(str.autoCheck, modifier = Modifier.weight(1f))
                    Switch(checked = autoCheck, onCheckedChange = { autoCheck = it })
                }

                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(str.autoGroupLabel, modifier = Modifier.weight(1f))
                    Switch(checked = categoryFolders, onCheckedChange = { categoryFolders = it })
                }

                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(str.autoUnpackLabel, modifier = Modifier.weight(1f))
                    Switch(checked = unpackOn, onCheckedChange = { unpackOn = it })
                }

                HorizontalDivider(color = spec.scheme.outlineVariant)
                Text(str.torSettingsTitle, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)

                OutlinedTextField(
                    value = torMaxPeers,
                    onValueChange = { v -> torMaxPeers = v.filter { it.isDigit() } },
                    label = { Text(str.torMaxPeersLabel) },
                    singleLine = true,
                    shape = RoundedCornerShape(14.dp),
                    modifier = Modifier.fillMaxWidth(),
                )
                OutlinedTextField(
                    value = torUpKB,
                    onValueChange = { v -> torUpKB = v.filter { it.isDigit() } },
                    label = { Text(str.torUpLimitLabel) },
                    singleLine = true,
                    shape = RoundedCornerShape(14.dp),
                    modifier = Modifier.fillMaxWidth(),
                )
                OutlinedTextField(
                    value = torStopRatio,
                    onValueChange = { v -> torStopRatio = v.filter { it.isDigit() || it == '.' } },
                    label = { Text(str.torStopRatioLabel) },
                    singleLine = true,
                    shape = RoundedCornerShape(14.dp),
                    modifier = Modifier.fillMaxWidth(),
                )
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(str.torDHTLabel, modifier = Modifier.weight(1f))
                    Switch(checked = torDHT, onCheckedChange = { torDHT = it })
                }

                Button(
                    onClick = {
                        onSaveSettings(
                            settings.copy(
                                conns = conns.roundToInt(),
                                maxActive = maxActive.toIntOrNull()?.coerceIn(1, 20) ?: settings.maxActive,
                                speedLimitOn = speedLimitOn,
                                speedLimitKB = speedLimitKB.toIntOrNull()?.coerceAtLeast(16) ?: settings.speedLimitKB,
                                autoCheck = autoCheck,
                                categoryFolders = categoryFolders,
                                unpackOn = unpackOn,
                                torMaxPeers = torMaxPeers.toIntOrNull()?.coerceIn(5, 500) ?: settings.torMaxPeers,
                                torUpKB = torUpKB.toIntOrNull()?.coerceAtLeast(0) ?: settings.torUpKB,
                                torStopRatio = torStopRatio.toDoubleOrNull()?.coerceAtLeast(0.0) ?: settings.torStopRatio,
                                torNoDHT = !torDHT,
                            ),
                            true,
                        )
                    },
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(14.dp),
                ) {
                    Text(str.save)
                }
            }
        }

        // External Browser Capture Guide Card
        LiquidGlassSurface(
            spec = spec,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(22.dp),
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Icon(Icons.Rounded.OpenInBrowser, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(20.dp))
                    Text(str.browserOpenExternal, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                }
                Text(
                    text = str.browserExternalTip,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }

        // About + Updates Card (using app_icon_light / app_icon_dark)
        LiquidGlassSurface(
            spec = spec,
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(22.dp),
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Image(
                        painter = painterResource(if (spec.dark) R.drawable.app_icon_dark else R.drawable.app_icon_light),
                        contentDescription = "VivaZipline",
                        modifier = Modifier
                            .size(48.dp)
                            .clip(RoundedCornerShape(12.dp)),
                    )
                    Column(modifier = Modifier.weight(1f)) {
                        Text(str.aboutTitle, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                        Text(
                            text = "v${version.ifBlank { "0.4.31" }}",
                            style = MaterialTheme.typography.labelMedium,
                            color = MaterialTheme.colorScheme.primary,
                            fontWeight = FontWeight.SemiBold,
                        )
                        Text(
                            text = str.aboutSubtitle,
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }

                upd?.let { u ->
                    when {
                        u.error.isNotBlank() -> Text(
                            u.error,
                            color = MaterialTheme.colorScheme.error,
                            style = MaterialTheme.typography.bodySmall,
                        )
                        u.version.isNotBlank() -> {
                            Row(
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(8.dp),
                            ) {
                                Text(
                                    text = String.format(Locale.US, str.updateAvailFmt, u.version),
                                    color = MaterialTheme.colorScheme.primary,
                                    fontWeight = FontWeight.SemiBold,
                                    modifier = Modifier.weight(1f),
                                )
                                if (u.page.isNotBlank()) {
                                    OutlinedButton(
                                        onClick = { openExternalUrl(context, u.page) },
                                        shape = RoundedCornerShape(12.dp),
                                        contentPadding = PaddingValues(horizontal = 12.dp, vertical = 6.dp),
                                    ) {
                                        Icon(Icons.Rounded.OpenInNew, contentDescription = null, modifier = Modifier.size(16.dp))
                                        Spacer(Modifier.width(4.dp))
                                        Text(str.releasePage, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                    }
                                }
                            }
                        }
                        u.checked > 0L -> Text(
                            text = str.upToDate,
                            color = MaterialTheme.colorScheme.primary,
                            style = MaterialTheme.typography.bodySmall,
                            fontWeight = FontWeight.Medium,
                        )
                    }
                }

                Column(
                    modifier = Modifier.fillMaxWidth(),
                    verticalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    OutlinedButton(
                        onClick = {
                            checking = true
                            scope.launch(Dispatchers.IO) {
                                val res = ZiplineEngine.checkUpdate()
                                withContext(Dispatchers.Main) {
                                    checking = false
                                    upd = res
                                    onUpdateInfo(res)
                                }
                            }
                        },
                        enabled = !checking,
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(44.dp),
                        shape = RoundedCornerShape(14.dp),
                        contentPadding = PaddingValues(horizontal = 14.dp, vertical = 8.dp),
                    ) {
                        Icon(Icons.Rounded.Refresh, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(6.dp))
                        Text(
                            text = if (checking) str.checkingUpdates else str.checkUpdates,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        OutlinedButton(
                            onClick = { changelogSheetOpen = true },
                            modifier = Modifier
                                .weight(1f)
                                .height(42.dp),
                            shape = RoundedCornerShape(14.dp),
                            contentPadding = PaddingValues(horizontal = 10.dp, vertical = 8.dp),
                        ) {
                            Icon(Icons.Rounded.Info, contentDescription = null, modifier = Modifier.size(16.dp))
                            Spacer(Modifier.width(6.dp))
                            Text(str.changelogTitle, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                        OutlinedButton(
                            onClick = { openExternalUrl(context, "https://github.com/jusix08062004/VivaZipline") },
                            modifier = Modifier
                                .weight(1f)
                                .height(42.dp),
                            shape = RoundedCornerShape(14.dp),
                            contentPadding = PaddingValues(horizontal = 10.dp, vertical = 8.dp),
                        ) {
                            Icon(Icons.Rounded.OpenInNew, contentDescription = null, modifier = Modifier.size(16.dp))
                            Spacer(Modifier.width(6.dp))
                            Text("GitHub", maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                    }
                }
            }
        }

        if (changelogSheetOpen) {
            val isRu = settings.lang == "ru"
            val fallbackEntries = remember(isRu) {
                if (isRu) {
                    listOf(
                        Triple(
                            "v0.4.31",
                            "2026-12-30",
                            listOf(
                                "Все 24 флага языков теперь рендерятся напрямую из векторных SVG-файлов без растровых PNG.",
                            ),
                        ),
                        Triple(
                            "v0.4.30",
                            "2026-12-30",
                            listOf(
                                "Добавлен встроенный сканер QR-кода (камера с фонариком + выбор из галереи) для мгновенной загрузки ссылок с ПК.",
                                "Установлены официальные флаги 4:3 из flag-icons для всех 24 языков и исправлена Палитра команд (Ctrl+K) на ПК.",
                            ),
                        ),
                        Triple(
                            "v0.4.29",
                            "2026-12-30",
                            listOf(
                                "Добавлены цветные векторные флаги для всех 24 языков и исправлена подсказка поиска языка.",
                                "Длинные имена торрент-файлов теперь сокращаются в середине с сохранением расширения, а на ПК исправлены палитра команд, отступы, QR-код в отдельном окне, Граббер и экспорт.",
                            ),
                        ),
                        Triple(
                            "v0.4.28",
                            "2026-12-30",
                            listOf(
                                "Добавлены QR-коды для ссылок и magnet, обновление истёкших HTTP-ссылок, облачные папки, очереди, очистка истории и авто-распаковка архивов.",
                                "Заполнена полная локализация всех экранов на 24 языка; на ПК добавлены палитра команд (Ctrl+K) и граббер сайтов.",
                            ),
                        ),
                        Triple(
                            "v0.4.27",
                            "2026-12-29",
                            listOf(
                                "Обновлено меню торрентов: выбор файлов, опции последовательной загрузки, 4-вкладочный инспектор (карта кусков, файлы, пиры/трекеры, логи) и настройки BitTorrent.",
                                "На ПК добавлена передача ссылок и magnet по QR-коду.",
                            ),
                        ),
                        Triple(
                            "v0.4.26",
                            "2026-12-27",
                            listOf(
                                "Исправлен автоматический показ окна ПК-версии при открытии .torrent-файлов.",
                            ),
                        ),
                        Triple(
                            "v0.4.25",
                            "2026-12-27",
                            listOf(
                                "Исправлено открытие завершённых торрент-файлов на Windows во время раздачи.",
                                "Добавлено обновление просроченных HTTP-ссылок для возобновления загрузок и динамическая история версий.",
                            ),
                        ),
                        Triple(
                            "v0.4.24",
                            "2026-12-27",
                            listOf(
                                "Повышена надёжность сохранения очереди и настроек при закрытии приложения.",
                            ),
                        ),
                        Triple(
                            "v0.4.23",
                            "2026-12-27",
                            listOf(
                                "Расширен интерфейс добавления торрентов, 5-вкладочный инспектор и вкладка настроек «Торренты» на ПК.",
                            ),
                        ),
                        Triple(
                            "v0.4.22",
                            "2026-12-23",
                            listOf(
                                "Обновлён графический движок интерфейса на ПК и сохранены фирменные цветовые палитры.",
                            ),
                        ),
                        Triple(
                            "v0.4.21",
                            "2026-12-23",
                            listOf(
                                "Исправлено выравнивание кнопок «Проверить обновления», «История версий» и GitHub в разделе «О программе».",
                            ),
                        ),
                        Triple(
                            "v0.4.20",
                            "2026-12-22",
                            listOf(
                                "Добавлен встроенный раздел истории версий (Changelog) в окно «О программе».",
                                "Путь хранения настроек и кэша профиля приведён к директории VivaZipline.",
                            ),
                        ),
                        Triple(
                            "v0.4.19",
                            "2026-12-13",
                            listOf(
                                "Обновлён выбор темы и языка в настройках и устранено наложение уведомлений.",
                                "Повышена чёткость границ и разделителей во всех 6 темах оформления.",
                            ),
                        ),
                        Triple(
                            "v0.4.18",
                            "2026-12-12",
                            listOf(
                                "Улучшена стабильность движка, автогруппировка и поддержка Split APK.",
                            ),
                        ),
                    )
                } else {
                    listOf(
                        Triple(
                            "v0.4.31",
                            "2026-12-30",
                            listOf(
                                "Switched all 24 language flags to direct vector SVG rendering without raster PNG files.",
                            ),
                        ),
                        Triple(
                            "v0.4.30",
                            "2026-12-30",
                            listOf(
                                "Added a built-in QR Code Scanner (live camera with torch + gallery image scan) for instant link transfer from PC.",
                                "Upgraded all 24 language flags using lipis/flag-icons and fixed the Desktop Command Palette (Ctrl+K).",
                            ),
                        ),
                        Triple(
                            "v0.4.29",
                            "2026-12-30",
                            listOf(
                                "Added colored vector flags for all 24 languages and fixed the language picker search hint.",
                                "Long torrent file names now keep extensions visible via middle ellipsis, alongside desktop fixes for Command Palette, Site Grabber, detached QR code, About/Update layout, and export filters.",
                            ),
                        ),
                        Triple(
                            "v0.4.28",
                            "2026-12-30",
                            listOf(
                                "Added QR code viewer, expired HTTP link refresh, cloud folder file selection, queues, history cleanup, and archive extraction.",
                                "Completed full 24-language localization on Android and desktop alongside Command Palette (Ctrl+K) and Site Grabber on desktop.",
                            ),
                        ),
                        Triple(
                            "v0.4.27",
                            "2026-12-29",
                            listOf(
                                "Upgraded Android torrent UI: per-file selection, sequential options, 4-tab Torrent Details sheet (piece map, files, peers/trackers, logs), and BitTorrent settings.",
                                "Added QR code link transfer on desktop.",
                            ),
                        ),
                        Triple(
                            "v0.4.26",
                            "2026-12-27",
                            listOf(
                                "Fixed automatic desktop window reveal when opening .torrent files.",
                            ),
                        ),
                        Triple(
                            "v0.4.25",
                            "2026-12-27",
                            listOf(
                                "Fixed opening completed torrent files on Windows while seeding.",
                                "Added HTTP URL refresh for expired download links and dynamic GitHub release history.",
                            ),
                        ),
                        Triple(
                            "v0.4.24",
                            "2026-12-27",
                            listOf(
                                "Improved clean queue and settings persistence on application shutdown.",
                            ),
                        ),
                        Triple(
                            "v0.4.23",
                            "2026-12-27",
                            listOf(
                                "Upgraded desktop torrent Add dialog, 5-tab Torrent Inspector, and Torrents settings tab.",
                            ),
                        ),
                        Triple(
                            "v0.4.22",
                            "2026-12-23",
                            listOf(
                                "Upgraded the desktop UI engine with modern controls while preserving Light and Dark palettes.",
                            ),
                        ),
                        Triple(
                            "v0.4.21",
                            "2026-12-23",
                            listOf(
                                "Aligned Check Updates, Changelog, and GitHub buttons inside the About card.",
                            ),
                        ),
                        Triple(
                            "v0.4.20",
                            "2026-12-22",
                            listOf(
                                "Added a built-in Changelog section in About VivaZipline.",
                                "Unified application data and settings directory naming under VivaZipline.",
                            ),
                        ),
                        Triple(
                            "v0.4.19",
                            "2026-12-13",
                            listOf(
                                "Redesigned theme & language pickers and prevented Toast stacking.",
                                "Strengthened border and divider visibility across all 6 themes.",
                            ),
                        ),
                        Triple(
                            "v0.4.18",
                            "2026-12-12",
                            listOf(
                                "Improved engine stability, auto-grouping, and signed Split APKs.",
                            ),
                        ),
                    )
                }
            }
            var remoteReleases by remember(isRu) { mutableStateOf<List<Triple<String, String, List<String>>>>(emptyList()) }
            var loadingChangelog by remember { mutableStateOf(false) }

            LaunchedEffect(changelogSheetOpen, isRu) {
                if (!changelogSheetOpen) return@LaunchedEffect
                loadingChangelog = true
                val fetched = withContext(Dispatchers.IO) {
                    fetchRemoteChangelogEntries(isRu)
                }
                if (fetched.isNotEmpty()) {
                    remoteReleases = fetched
                }
                loadingChangelog = false
            }

            val changelogEntries = if (remoteReleases.isNotEmpty()) remoteReleases else fallbackEntries

            ModalBottomSheet(
                onDismissRequest = { changelogSheetOpen = false },
                containerColor = spec.scheme.surface,
            ) {
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .verticalScroll(rememberScrollState())
                        .padding(horizontal = 16.dp)
                        .padding(bottom = 24.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        Text(
                            str.changelogTitle,
                            style = MaterialTheme.typography.titleMedium,
                            fontWeight = FontWeight.Bold,
                            modifier = Modifier.weight(1f),
                        )
                        if (loadingChangelog) {
                            Text(
                                text = "...",
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.primary,
                            )
                        }
                    }
                    changelogEntries.forEachIndexed { idx, (ver, date, items) ->
                        Surface(
                            modifier = Modifier.fillMaxWidth(),
                            shape = RoundedCornerShape(16.dp),
                            color = spec.scheme.surfaceVariant.copy(alpha = 0.55f),
                            border = BorderStroke(1.dp, spec.scheme.outlineVariant),
                        ) {
                            Column(
                                modifier = Modifier.padding(14.dp),
                                verticalArrangement = Arrangement.spacedBy(6.dp),
                            ) {
                                Row(
                                    verticalAlignment = Alignment.CenterVertically,
                                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                                ) {
                                    Surface(
                                        shape = RoundedCornerShape(8.dp),
                                        color = if (idx == 0) MaterialTheme.colorScheme.primary.copy(alpha = 0.16f) else spec.scheme.surface,
                                    ) {
                                        Text(
                                            text = ver,
                                            style = MaterialTheme.typography.labelMedium,
                                            fontWeight = FontWeight.Bold,
                                            color = if (idx == 0) MaterialTheme.colorScheme.primary else spec.scheme.onSurface,
                                            modifier = Modifier.padding(horizontal = 8.dp, vertical = 3.dp),
                                        )
                                    }
                                    Text(
                                        text = date,
                                        style = MaterialTheme.typography.labelSmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    )
                                }
                                items.forEach { line ->
                                    Text(
                                        text = "• $line",
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurface,
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }

        Spacer(Modifier.height(6.dp))
    }
}

@Composable
private fun AddDownloadDialog(
    str: MobileStrings,
    initialUrl: String,
    initialName: String,
    initialTorrent: String,
    defaultConns: Int,
    queues: List<QueueItem>,
    onScanQr: () -> Unit,
    onDismiss: () -> Unit,
    onSubmit: (url: String, torrent: String, name: String, queueId: String, conns: Int, variant: Int, startNow: Boolean, selectFiles: List<Int>?, seq: Boolean, ends: Boolean, isCloudFolder: Boolean) -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()

    var url by remember { mutableStateOf(initialUrl) }
    var torrentPath by remember { mutableStateOf(initialTorrent) }
    var name by remember { mutableStateOf(initialName) }
    var conns by remember { mutableFloatStateOf(defaultConns.toFloat().coerceIn(1f, 32f)) }
    var probing by remember { mutableStateOf(false) }
    var probeRes by remember { mutableStateOf<ProbeResult?>(null) }
    var torrentProbe by remember { mutableStateOf<dev.vivazipline.engine.TorrentProbeInfo?>(null) }
    var cloudFolder by remember { mutableStateOf<CloudFolderInfo?>(null) }
    var skippedCloud by remember { mutableStateOf<Set<Int>>(emptySet()) }
    var selectedQueueId by remember { mutableStateOf("") }
    var selectedVariant by remember { mutableIntStateOf(0) }
    var skippedFiles by remember { mutableStateOf<Set<Int>>(emptySet()) }
    var torSeq by remember { mutableStateOf(false) }
    var torEnds by remember { mutableStateOf(false) }

    fun applyTorrentMetadata(info: dev.vivazipline.engine.TorrentProbeInfo) {
        torrentProbe = info
        if (info.name.isNotBlank() && name.isBlank()) {
            name = info.name
        }
        val initialSkipped = info.files.filter { it.skip }.map { it.index }.toSet()
        skippedFiles = initialSkipped
    }

    LaunchedEffect(initialTorrent) {
        if (initialTorrent.isNotBlank()) {
            probing = true
            val info = withContext(Dispatchers.IO) { ZiplineEngine.probeTorrentFile(initialTorrent) }
            probing = false
            applyTorrentMetadata(info)
        }
    }

    LaunchedEffect(initialUrl) {
        val u = initialUrl.trim()
        if (u.startsWith("http://", ignoreCase = true) ||
            u.startsWith("https://", ignoreCase = true) ||
            u.startsWith("ftp://", ignoreCase = true) ||
            u.startsWith("magnet:", ignoreCase = true) ||
            u.endsWith(".torrent", ignoreCase = true)
        ) {
            probing = true
            val res = withContext(Dispatchers.IO) { ZiplineEngine.probe(u) }
            probing = false
            probeRes = res
            cloudFolder = res.cloud
            skippedCloud = emptySet()
            if (res.name.isNotBlank() && name.isBlank()) {
                name = res.name
            }
            if (res.variants.isNotEmpty()) {
                selectedVariant = 0
            }
            res.torrent?.let { applyTorrentMetadata(it) }
        }
    }

    val torrentPicker = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.OpenDocument(),
    ) { uri: Uri? ->
        if (uri != null) {
            probing = true
            scope.launch(Dispatchers.IO) {
                val copied = copyUriToCache(context, uri)
                val info = copied?.let { ZiplineEngine.probeTorrentFile(it.absolutePath) }
                withContext(Dispatchers.Main) {
                    probing = false
                    if (copied != null) {
                        torrentPath = copied.absolutePath
                        if (name.isBlank()) name = copied.nameWithoutExtension
                        if (info != null) {
                            applyTorrentMetadata(info)
                        }
                    }
                }
            }
        }
    }

    val isCloudMode = cloudFolder != null && cloudFolder!!.files.isNotEmpty()
    val isTorrentMode = !isCloudMode && (torrentPath.isNotBlank() ||
        torrentProbe != null ||
        url.trim().startsWith("magnet:", ignoreCase = true) ||
        url.trim().endsWith(".torrent", ignoreCase = true))

    fun currentSelectedFiles(): List<Int>? {
        cloudFolder?.let { cf ->
            if (cf.files.isEmpty()) return null
            return cf.files.indices.filter { it !in skippedCloud }
        }
        val tp = torrentProbe ?: return null
        if (tp.files.isEmpty()) return null
        return tp.files.filter { it.index !in skippedFiles }.map { it.index }
    }

    AlertDialog(
        onDismissRequest = onDismiss,
        properties = DialogProperties(usePlatformDefaultWidth = false),
        modifier = Modifier
            .fillMaxWidth(0.94f)
            .widthIn(max = 500.dp),
        title = { Text(str.addLink, fontWeight = FontWeight.Bold) },
        text = {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                OutlinedTextField(
                    value = url,
                    onValueChange = {
                        url = it
                        if (!it.trim().startsWith("magnet:", ignoreCase = true) && !it.trim().endsWith(".torrent", ignoreCase = true) && torrentPath.isBlank()) {
                            torrentProbe = null
                        }
                    },
                    label = { Text(str.urlHint) },
                    trailingIcon = {
                        IconButton(onClick = onScanQr) {
                            Icon(Icons.Rounded.QrCodeScanner, contentDescription = str.scanQrTitle)
                        }
                    },
                    singleLine = true,
                    shape = RoundedCornerShape(14.dp),
                    modifier = Modifier.fillMaxWidth(),
                )

                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    OutlinedButton(
                        onClick = {
                            probing = true
                            val target = url.trim()
                            scope.launch(Dispatchers.IO) {
                                val res = ZiplineEngine.probe(target)
                                withContext(Dispatchers.Main) {
                                    probing = false
                                    probeRes = res
                                    cloudFolder = res.cloud
                                    skippedCloud = emptySet()
                                    if (res.name.isNotBlank() && name.isBlank()) {
                                        name = res.name
                                    }
                                    if (res.variants.isNotEmpty()) {
                                        selectedVariant = 0
                                    }
                                    res.torrent?.let { applyTorrentMetadata(it) }
                                }
                            }
                        },
                        enabled = !probing && url.isNotBlank(),
                        modifier = Modifier
                            .weight(1f)
                            .height(42.dp),
                        shape = RoundedCornerShape(12.dp),
                        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
                    ) {
                        Icon(Icons.Rounded.Search, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(5.dp))
                        Text(
                            text = if (probing) str.probing else str.probeBtn,
                            fontSize = 13.sp,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }

                    OutlinedButton(
                        onClick = { torrentPicker.launch(arrayOf("application/x-bittorrent", "*/*")) },
                        modifier = Modifier
                            .weight(1f)
                            .height(42.dp),
                        shape = RoundedCornerShape(12.dp),
                        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
                    ) {
                        Icon(Icons.Rounded.AttachFile, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(5.dp))
                        Text(
                            text = str.pickTorrent,
                            fontSize = 13.sp,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                }

                if (torrentPath.isNotBlank()) {
                    Surface(
                        shape = RoundedCornerShape(10.dp),
                        color = MaterialTheme.colorScheme.primary.copy(alpha = 0.10f),
                        border = BorderStroke(0.75.dp, MaterialTheme.colorScheme.primary.copy(alpha = 0.30f)),
                        modifier = Modifier.fillMaxWidth(),
                    ) {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(horizontal = 10.dp, vertical = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(6.dp),
                        ) {
                            Icon(
                                Icons.Rounded.AttachFile,
                                contentDescription = null,
                                modifier = Modifier.size(15.dp),
                                tint = MaterialTheme.colorScheme.primary,
                            )
                            Text(
                                text = File(torrentPath).name,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.primary,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                                modifier = Modifier.weight(1f),
                            )
                            IconButton(
                                onClick = {
                                    torrentPath = ""
                                    torrentProbe = null
                                },
                                modifier = Modifier.size(22.dp),
                            ) {
                                Icon(
                                    Icons.Rounded.Close,
                                    contentDescription = null,
                                    modifier = Modifier.size(14.dp),
                                    tint = MaterialTheme.colorScheme.primary,
                                )
                            }
                        }
                    }
                }

                torrentProbe?.let { tp ->
                    Surface(
                        shape = RoundedCornerShape(14.dp),
                        color = MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.50f),
                        border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
                        modifier = Modifier.fillMaxWidth(),
                    ) {
                        Column(
                            modifier = Modifier.padding(12.dp),
                            verticalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(6.dp),
                            ) {
                                Text(
                                    text = str.torMetaTitle,
                                    style = MaterialTheme.typography.labelLarge,
                                    fontWeight = FontWeight.Bold,
                                    modifier = Modifier.weight(1f),
                                )
                                if (tp.isPrivate) {
                                    Surface(
                                        shape = RoundedCornerShape(6.dp),
                                        color = MaterialTheme.colorScheme.primary.copy(alpha = 0.14f),
                                    ) {
                                        Text(
                                            text = str.torPrivate,
                                            style = MaterialTheme.typography.labelSmall,
                                            fontWeight = FontWeight.Bold,
                                            color = MaterialTheme.colorScheme.primary,
                                            modifier = Modifier.padding(horizontal = 6.dp, vertical = 2.dp),
                                        )
                                    }
                                }
                            }

                            if (tp.error.isNotBlank()) {
                                Text(tp.error, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                            } else {
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                                    verticalAlignment = Alignment.CenterVertically,
                                ) {
                                    if (tp.pieces > 0 && tp.pieceLen > 0) {
                                        Text(
                                            text = String.format(Locale.US, str.torPiecesFmt, tp.pieces, formatBytes(tp.pieceLen, str)),
                                            style = MaterialTheme.typography.labelSmall,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                                        )
                                    }
                                    if (tp.trackers > 0) {
                                        Text(
                                            text = "• ${String.format(Locale.US, str.torTrackersCountFmt, tp.trackers)}",
                                            style = MaterialTheme.typography.labelSmall,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                                        )
                                    }
                                }

                                if (tp.files.isNotEmpty()) {
                                    val selectedFiles = tp.files.filter { it.index !in skippedFiles }
                                    val selectedBytes = selectedFiles.sumOf { it.size }
                                    Row(
                                        modifier = Modifier.fillMaxWidth(),
                                        verticalAlignment = Alignment.CenterVertically,
                                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                                    ) {
                                        Text(
                                            text = String.format(Locale.US, str.torFilesSummaryFmt, selectedFiles.size, tp.files.size, formatBytes(selectedBytes, str)),
                                            style = MaterialTheme.typography.labelMedium,
                                            fontWeight = FontWeight.SemiBold,
                                            modifier = Modifier.weight(1f),
                                        )
                                        TextButton(
                                            onClick = { skippedFiles = emptySet() },
                                            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 2.dp),
                                        ) {
                                            Text(str.torSelectAll, fontSize = 11.sp)
                                        }
                                        TextButton(
                                            onClick = { skippedFiles = tp.files.map { it.index }.toSet() },
                                            contentPadding = PaddingValues(horizontal = 8.dp, vertical = 2.dp),
                                        ) {
                                            Text(str.torSelectNone, fontSize = 11.sp)
                                        }
                                    }

                                    Column(
                                        modifier = Modifier
                                            .fillMaxWidth()
                                            .clip(RoundedCornerShape(10.dp))
                                            .background(MaterialTheme.colorScheme.surface.copy(alpha = 0.65f))
                                            .padding(6.dp),
                                        verticalArrangement = Arrangement.spacedBy(2.dp),
                                    ) {
                                        tp.files.take(24).forEach { tf ->
                                            val checked = tf.index !in skippedFiles
                                            Row(
                                                modifier = Modifier
                                                    .fillMaxWidth()
                                                    .clickable {
                                                        skippedFiles = if (checked) skippedFiles + tf.index else skippedFiles - tf.index
                                                    }
                                                    .padding(vertical = 2.dp, horizontal = 4.dp),
                                                verticalAlignment = Alignment.CenterVertically,
                                                horizontalArrangement = Arrangement.spacedBy(6.dp),
                                            ) {
                                                Checkbox(
                                                    checked = checked,
                                                    onCheckedChange = { on ->
                                                        skippedFiles = if (on) skippedFiles - tf.index else skippedFiles + tf.index
                                                    },
                                                    modifier = Modifier.size(20.dp),
                                                )
                                                MiddleEllipsisFileName(
                                                    text = tf.path,
                                                    style = MaterialTheme.typography.bodySmall,
                                                    color = MaterialTheme.colorScheme.onSurface,
                                                    modifier = Modifier.weight(1f),
                                                )
                                                Text(
                                                    text = formatBytes(tf.size, str),
                                                    style = MaterialTheme.typography.labelSmall,
                                                    fontFamily = FontFamily.Monospace,
                                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                                )
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }

                if (isTorrentMode) {
                    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { torSeq = !torSeq }
                                .padding(vertical = 2.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            Checkbox(checked = torSeq, onCheckedChange = { torSeq = it }, modifier = Modifier.size(20.dp))
                            Text(str.torSequential, style = MaterialTheme.typography.bodySmall)
                        }
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { torEnds = !torEnds }
                                .padding(vertical = 2.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            Checkbox(checked = torEnds, onCheckedChange = { torEnds = it }, modifier = Modifier.size(20.dp))
                            Text(str.torFirstLast, style = MaterialTheme.typography.bodySmall)
                        }
                    }
                }

                probeRes?.let { res ->
                    if (res.error.isNotBlank()) {
                        Text(res.error, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                    } else if (res.variants.isNotEmpty()) {
                        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                            res.variants.forEachIndexed { idx, v ->
                                FilterChip(
                                    selected = selectedVariant == idx,
                                    onClick = { selectedVariant = idx },
                                    label = { Text(v.label) },
                                )
                            }
                        }
                    }
                }

                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text(str.fileNameLabel) },
                    singleLine = true,
                    shape = RoundedCornerShape(14.dp),
                    modifier = Modifier.fillMaxWidth(),
                )

                cloudFolder?.let { cf ->
                    if (cf.files.isNotEmpty()) {
                        Surface(
                            shape = RoundedCornerShape(14.dp),
                            color = MaterialTheme.colorScheme.surfaceVariant.copy(alpha = 0.50f),
                            border = BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant),
                            modifier = Modifier.fillMaxWidth(),
                        ) {
                            Column(
                                modifier = Modifier.padding(12.dp),
                                verticalArrangement = Arrangement.spacedBy(8.dp),
                            ) {
                                Text(
                                    text = String.format(Locale.US, str.cloudFolderFmt, cf.service, cf.files.size),
                                    style = MaterialTheme.typography.labelLarge,
                                    fontWeight = FontWeight.Bold,
                                )
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                                ) {
                                    TextButton(onClick = { skippedCloud = emptySet() }) { Text(str.torSelectAll, fontSize = 11.sp) }
                                    TextButton(onClick = { skippedCloud = cf.files.indices.toSet() }) { Text(str.torSelectNone, fontSize = 11.sp) }
                                }
                                cf.files.take(24).forEachIndexed { idx, f ->
                                    val checked = idx !in skippedCloud
                                    Row(
                                        modifier = Modifier
                                            .fillMaxWidth()
                                            .clickable {
                                                skippedCloud = if (checked) skippedCloud + idx else skippedCloud - idx
                                            }
                                            .padding(vertical = 2.dp),
                                        verticalAlignment = Alignment.CenterVertically,
                                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                                    ) {
                                        Checkbox(
                                            checked = checked,
                                            onCheckedChange = { on ->
                                                skippedCloud = if (on) skippedCloud - idx else skippedCloud + idx
                                            },
                                            modifier = Modifier.size(20.dp),
                                        )
                                        Text(
                                            text = f.name,
                                            style = MaterialTheme.typography.bodySmall,
                                            maxLines = 1,
                                            overflow = TextOverflow.Ellipsis,
                                            modifier = Modifier.weight(1f),
                                        )
                                        if (f.size >= 0L) {
                                            Text(
                                                text = formatBytes(f.size, str),
                                                style = MaterialTheme.typography.labelSmall,
                                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                            )
                                        }
                                    }
                                }
                            }
                        }
                    }
                }

                if (queues.size > 1) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .horizontalScroll(rememberScrollState()),
                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                    ) {
                        queues.forEach { q ->
                            FilterChip(
                                selected = selectedQueueId == q.id,
                                onClick = { selectedQueueId = if (selectedQueueId == q.id) "" else q.id },
                                label = { Text(q.name, fontSize = 12.sp) },
                            )
                        }
                    }
                }

                if (!isTorrentMode && !isCloudMode) {
                    Column {
                        Text(String.format(Locale.US, str.threadsFmt, conns.roundToInt()), style = MaterialTheme.typography.labelLarge)
                        Slider(
                            value = conns,
                            onValueChange = { conns = it },
                            valueRange = 1f..32f,
                            steps = 30,
                        )
                    }
                }
            }
        },
        confirmButton = {
            Row(
                horizontalArrangement = Arrangement.spacedBy(6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                TextButton(
                    onClick = {
                        onSubmit(url.trim(), torrentPath, name.trim(), selectedQueueId, conns.roundToInt(), selectedVariant, false, currentSelectedFiles(), torSeq, torEnds, isCloudMode)
                    },
                    enabled = url.isNotBlank() || torrentPath.isNotBlank(),
                    contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
                ) {
                    Text(str.addPaused, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
                Button(
                    onClick = {
                        onSubmit(url.trim(), torrentPath, name.trim(), selectedQueueId, conns.roundToInt(), selectedVariant, true, currentSelectedFiles(), torSeq, torEnds, isCloudMode)
                    },
                    enabled = url.isNotBlank() || torrentPath.isNotBlank(),
                    contentPadding = PaddingValues(horizontal = 14.dp, vertical = 6.dp),
                ) {
                    Text(str.startNow, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
            ) {
                Text(str.cancel, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        },
    )
}

@OptIn(ExperimentalMaterial3Api::class, ExperimentalLayoutApi::class)
@Composable
private fun DetailBottomSheet(
    spec: GlassThemeSpec,
    str: MobileStrings,
    downloadId: String,
    onCopyToast: (String) -> Unit,
    onDismiss: () -> Unit,
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var detail by remember { mutableStateOf<DownloadDetail?>(null) }
    var activeTorTab by remember { mutableIntStateOf(0) }
    var qrMatrix by remember { mutableStateOf<QrMatrix?>(null) }
    var qrTargetUrl by remember { mutableStateOf("") }
    var refreshDialogOpen by remember { mutableStateOf(false) }
    var refreshUrlInput by remember { mutableStateOf("") }

    LaunchedEffect(downloadId) {
        while (true) {
            val d = withContext(Dispatchers.IO) { ZiplineEngine.detail(downloadId) }
            detail = d
            val active = d.item?.status in listOf("downloading", "connecting", "queued") || (d.item?.torrent?.seeding == true)
            delay(if (active) 450L else 1200L)
        }
    }

    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = spec.scheme.surface,
    ) {
        val d = detail
        val item = d?.item
        if (d == null || item == null) {
            Box(Modifier.fillMaxWidth().padding(24.dp)) {
                Text("...")
            }
            return@ModalBottomSheet
        }

        val tv = item.torrent
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Text(item.name.ifBlank { item.url }, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
            if (tv == null) {
                Text(item.url, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            } else {
                val upText = if (tv.up > 0) formatSpeed(tv.up, str) else "—"
                val dlText = if (item.speed > 0) formatSpeed(item.speed, str) else "—"
                Text(
                    text = "${localizedStatus(item.status, str)} • ↓ $dlText • ↑ $upText • ${str.torRatioLabel} ${String.format(Locale.US, "%.2f", tv.ratio)}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }

            if (item.status == "completed") {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Button(
                        onClick = { openDownloadedFile(context, item) },
                        modifier = Modifier.weight(1f),
                    ) {
                        Icon(Icons.Rounded.OpenInNew, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(6.dp))
                        Text(str.openFile, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                    OutlinedButton(
                        onClick = {
                            scope.launch(Dispatchers.IO) {
                                val ok = exportToPublicDownloads(context, item)
                                withContext(Dispatchers.Main) {
                                    if (ok) Toast.makeText(context, str.exportedToast, Toast.LENGTH_SHORT).show()
                                }
                            }
                        },
                        modifier = Modifier.weight(1f),
                    ) {
                        Icon(Icons.Rounded.FolderOpen, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(6.dp))
                        Text(str.exportDownloads, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                }
            }

            // Extra actions row: QR Code, Redownload, Refresh URL, Extract archive
            val qrSource = tv?.magnet?.takeIf { it.isNotBlank() } ?: item.url
            FlowRow(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
                verticalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                if (qrSource.isNotBlank()) {
                    OutlinedButton(
                        onClick = {
                            scope.launch(Dispatchers.IO) {
                                val mat = ZiplineEngine.encodeQr(qrSource)
                                withContext(Dispatchers.Main) {
                                    if (mat.ok) {
                                        qrTargetUrl = qrSource
                                        qrMatrix = mat
                                    } else {
                                        val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager
                                        cm?.setPrimaryClip(ClipData.newPlainText("url", qrSource))
                                        onCopyToast(str.linkCopied)
                                    }
                                }
                            }
                        },
                        shape = RoundedCornerShape(12.dp),
                        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
                    ) {
                        Icon(Icons.Rounded.QrCode2, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(str.showQr, fontSize = 12.sp)
                    }
                }
                if (tv == null && item.status != "completed") {
                    OutlinedButton(
                        onClick = {
                            refreshUrlInput = item.url
                            refreshDialogOpen = true
                        },
                        shape = RoundedCornerShape(12.dp),
                        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
                    ) {
                        Icon(Icons.Rounded.Refresh, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(str.refreshLink, fontSize = 12.sp)
                    }
                }
                if (item.status == "completed" && item.name.lowercase(Locale.ROOT).let { n ->
                        n.endsWith(".zip") || n.endsWith(".tar") || n.endsWith(".tar.gz") || n.endsWith(".tgz") || n.endsWith(".tar.bz2")
                    }) {
                    OutlinedButton(
                        onClick = {
                            scope.launch(Dispatchers.IO) { ZiplineEngine.unpackNow(item.id) }
                            onCopyToast(str.unpackingToast)
                        },
                        shape = RoundedCornerShape(12.dp),
                        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
                    ) {
                        Icon(Icons.Rounded.Archive, contentDescription = null, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(str.unpackNow, fontSize = 12.sp)
                    }
                }
                OutlinedButton(
                    onClick = {
                        scope.launch(Dispatchers.IO) { ZiplineEngine.redownload(item.id) }
                    },
                    shape = RoundedCornerShape(12.dp),
                    contentPadding = PaddingValues(horizontal = 10.dp, vertical = 6.dp),
                ) {
                    Icon(Icons.Rounded.Refresh, contentDescription = null, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(4.dp))
                    Text(str.redownload, fontSize = 12.sp)
                }
            }

            qrMatrix?.let { mat ->
                AlertDialog(
                    onDismissRequest = { qrMatrix = null },
                    title = { Text(str.showQr, fontWeight = FontWeight.Bold) },
                    text = {
                        Column(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalAlignment = Alignment.CenterHorizontally,
                            verticalArrangement = Arrangement.spacedBy(10.dp),
                        ) {
                            Text(
                                text = str.qrDesc,
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                textAlign = TextAlign.Center,
                            )
                            Surface(
                                shape = RoundedCornerShape(14.dp),
                                color = Color.White,
                                modifier = Modifier.size(220.dp),
                            ) {
                                Canvas(modifier = Modifier.fillMaxSize().padding(14.dp)) {
                                    val n = mat.size.coerceAtLeast(1)
                                    val cell = size.minDimension / n.toFloat()
                                    mat.rows.forEachIndexed { y, row ->
                                        for (x in row.indices) {
                                            if (row[x] == '1') {
                                                drawRect(
                                                    color = Color.Black,
                                                    topLeft = Offset(x * cell, y * cell),
                                                    size = Size(cell + 0.5f, cell + 0.5f),
                                                )
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    },
                    confirmButton = {
                        Button(
                            onClick = {
                                val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager
                                cm?.setPrimaryClip(ClipData.newPlainText("url", qrTargetUrl))
                                onCopyToast(str.linkCopied)
                                qrMatrix = null
                            },
                        ) {
                            Icon(Icons.Rounded.ContentCopy, contentDescription = null, modifier = Modifier.size(16.dp))
                            Spacer(Modifier.width(6.dp))
                            Text(str.copyLink)
                        }
                    },
                    dismissButton = {
                        TextButton(onClick = { qrMatrix = null }) { Text(str.close) }
                    },
                )
            }

            if (refreshDialogOpen) {
                AlertDialog(
                    onDismissRequest = { refreshDialogOpen = false },
                    title = { Text(str.refreshLink, fontWeight = FontWeight.Bold) },
                    text = {
                        OutlinedTextField(
                            value = refreshUrlInput,
                            onValueChange = { refreshUrlInput = it },
                            label = { Text(str.refreshLinkHint) },
                            singleLine = true,
                            shape = RoundedCornerShape(12.dp),
                            modifier = Modifier.fillMaxWidth(),
                        )
                    },
                    confirmButton = {
                        Button(
                            onClick = {
                                val target = refreshUrlInput.trim()
                                refreshDialogOpen = false
                                scope.launch(Dispatchers.IO) {
                                    val r = ZiplineEngine.replaceUrl(item.id, target)
                                    withContext(Dispatchers.Main) {
                                        if (r.ok) onCopyToast(str.refreshLinkDone) else if (r.error.isNotBlank()) onCopyToast(r.error)
                                    }
                                }
                            },
                            enabled = refreshUrlInput.isNotBlank(),
                        ) {
                            Text(str.save)
                        }
                    },
                    dismissButton = {
                        TextButton(onClick = { refreshDialogOpen = false }) { Text(str.cancel) }
                    },
                )
            }

            if (tv != null) {
                val tabs = listOf(
                    str.torOverviewTab,
                    "${str.torFilesTab} (${tv.files.size.coerceAtLeast(tv.fileCount)})",
                    "${str.torPeersTab} (${tv.peers})",
                    str.torLogsTab,
                )
                ScrollableTabRow(
                    selectedTabIndex = activeTorTab,
                    edgePadding = 0.dp,
                    containerColor = Color.Transparent,
                ) {
                    tabs.forEachIndexed { idx, title ->
                        Tab(
                            selected = activeTorTab == idx,
                            onClick = { activeTorTab = idx },
                            text = { Text(title, maxLines = 1) },
                        )
                    }
                }

                when (activeTorTab) {
                    0 -> {
                        if (tv.pieceMap.isNotEmpty()) {
                            Text(str.torPiecesHeader, style = MaterialTheme.typography.labelLarge, fontWeight = FontWeight.SemiBold)
                            val green = Color(0xFF10B981)
                            val blue = MaterialTheme.colorScheme.primary
                            val muted = spec.scheme.surfaceVariant
                            Canvas(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .height(14.dp)
                                    .clip(RoundedCornerShape(6.dp))
                                    .background(muted),
                            ) {
                                val count = tv.pieceMap.size
                                val w = size.width / count.coerceAtLeast(1)
                                for (i in 0 until count) {
                                    val c = when (tv.pieceMap[i].toInt()) {
                                        2 -> green
                                        1 -> blue
                                        else -> muted
                                    }
                                    drawRect(
                                        color = c,
                                        topLeft = Offset(i * w, 0f),
                                        size = Size((w + 0.6f), size.height),
                                    )
                                }
                            }
                        }

                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            DetailMetricBox(
                                label = str.torUploadedLabel,
                                value = formatBytes(tv.uploaded, str),
                                spec = spec,
                                modifier = Modifier.weight(1f),
                            )
                            DetailMetricBox(
                                label = str.torRatioLabel,
                                value = String.format(Locale.US, "%.2f", tv.ratio),
                                spec = spec,
                                modifier = Modifier.weight(1f),
                            )
                        }

                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            if (tv.magnet.isNotBlank()) {
                                OutlinedButton(
                                    onClick = {
                                        val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager
                                        cm?.setPrimaryClip(ClipData.newPlainText("magnet", tv.magnet))
                                        onCopyToast(str.torMagnetCopied)
                                    },
                                    modifier = Modifier.weight(1f),
                                    shape = RoundedCornerShape(12.dp),
                                ) {
                                    Text(str.torCopyMagnet, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                }
                            }
                            if (item.status == "completed") {
                                OutlinedButton(
                                    onClick = {
                                        scope.launch(Dispatchers.IO) { ZiplineEngine.toggleTorrentShare(item.id, tv.seeding) }
                                    },
                                    modifier = Modifier.weight(1f),
                                    shape = RoundedCornerShape(12.dp),
                                ) {
                                    Text(
                                        text = if (tv.seeding) str.stopSharing else str.shareAgain,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                    )
                                }
                            }
                            OutlinedButton(
                                onClick = {
                                    scope.launch(Dispatchers.IO) { ZiplineEngine.recheckTorrent(item.id) }
                                },
                                enabled = !tv.checking,
                                modifier = Modifier.weight(1f),
                                shape = RoundedCornerShape(12.dp),
                            ) {
                                Text(
                                    text = if (tv.checking) String.format(Locale.US, str.torRechecking, tv.checkPct) else str.torRecheck,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                            }
                        }

                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(str.torSequential, style = MaterialTheme.typography.bodySmall, modifier = Modifier.weight(1f))
                            Switch(
                                checked = tv.seq,
                                onCheckedChange = { on ->
                                    scope.launch(Dispatchers.IO) {
                                        ZiplineEngine.setTorrentOptions(item.id, seq = on)
                                    }
                                },
                            )
                        }
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(str.torFirstLast, style = MaterialTheme.typography.bodySmall, modifier = Modifier.weight(1f))
                            Switch(
                                checked = tv.ends,
                                onCheckedChange = { on ->
                                    scope.launch(Dispatchers.IO) {
                                        ZiplineEngine.setTorrentOptions(item.id, ends = on)
                                    }
                                },
                            )
                        }
                    }

                    1 -> {
                        if (tv.files.isEmpty()) {
                            Text(str.probing, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        } else {
                            tv.files.forEach { tf ->
                                Surface(
                                    shape = RoundedCornerShape(12.dp),
                                    color = spec.scheme.surfaceVariant.copy(alpha = 0.55f),
                                    border = BorderStroke(1.dp, spec.scheme.outlineVariant),
                                    modifier = Modifier.fillMaxWidth(),
                                ) {
                                    Column(
                                        modifier = Modifier.padding(10.dp),
                                        verticalArrangement = Arrangement.spacedBy(6.dp),
                                    ) {
                                        Row(
                                            verticalAlignment = Alignment.CenterVertically,
                                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                                        ) {
                                            Checkbox(
                                                checked = !tf.skip,
                                                onCheckedChange = { want ->
                                                    val nextSel = tv.files
                                                        .filter { if (it.index == tf.index) want else !it.skip }
                                                        .map { it.index }
                                                    scope.launch(Dispatchers.IO) {
                                                        ZiplineEngine.setTorrentOptions(item.id, selectFiles = nextSel)
                                                    }
                                                },
                                                modifier = Modifier.size(22.dp),
                                            )
                                            MiddleEllipsisFileName(
                                                text = tf.path,
                                                style = MaterialTheme.typography.bodySmall,
                                                fontWeight = FontWeight.Medium,
                                                color = MaterialTheme.colorScheme.onSurface,
                                                modifier = Modifier.weight(1f),
                                            )
                                            Text(
                                                text = formatBytes(tf.size, str),
                                                style = MaterialTheme.typography.labelSmall,
                                                fontFamily = FontFamily.Monospace,
                                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                            )
                                        }
                                        if (!tf.skip) {
                                            LinearProgressIndicator(
                                                progress = { tf.done.toFloat().coerceIn(0f, 1f) },
                                                modifier = Modifier
                                                    .fillMaxWidth()
                                                    .height(4.dp)
                                                    .clip(RoundedCornerShape(2.dp)),
                                            )
                                        }
                                    }
                                }
                            }
                        }
                    }

                    2 -> {
                        Text("${str.torTrackersHeader} (${tv.trackers.size})", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                        if (tv.trackers.isEmpty()) {
                            Text(str.torNoTrackers, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        } else {
                            tv.trackers.forEach { tr ->
                                Surface(
                                    shape = RoundedCornerShape(10.dp),
                                    color = spec.scheme.surfaceVariant.copy(alpha = 0.55f),
                                    modifier = Modifier.fillMaxWidth(),
                                ) {
                                    Row(
                                        modifier = Modifier.padding(horizontal = 10.dp, vertical = 8.dp),
                                        verticalAlignment = Alignment.CenterVertically,
                                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                                    ) {
                                        Text(
                                            text = "T${tr.tier + 1}",
                                            style = MaterialTheme.typography.labelSmall,
                                            fontWeight = FontWeight.Bold,
                                            color = MaterialTheme.colorScheme.primary,
                                        )
                                        Text(
                                            text = tr.url,
                                            style = MaterialTheme.typography.bodySmall,
                                            fontFamily = FontFamily.Monospace,
                                            maxLines = 1,
                                            overflow = TextOverflow.Ellipsis,
                                            modifier = Modifier.weight(1f),
                                        )
                                        Text(
                                            text = "${tr.seeders}/${tr.peers} ${tr.status}",
                                            style = MaterialTheme.typography.labelSmall,
                                            color = if (tr.fails > 0) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.onSurfaceVariant,
                                            maxLines = 1,
                                        )
                                    }
                                }
                            }
                        }

                        HorizontalDivider(color = spec.scheme.outlineVariant)
                        Text("${str.torPeersHeader} (${tv.peerList.size})", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                        if (tv.peerList.isEmpty()) {
                            Text(str.torNoPeers, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        } else {
                            tv.peerList.forEach { p ->
                                Surface(
                                    shape = RoundedCornerShape(10.dp),
                                    color = spec.scheme.surfaceVariant.copy(alpha = 0.45f),
                                    modifier = Modifier.fillMaxWidth(),
                                ) {
                                    Row(
                                        modifier = Modifier.padding(horizontal = 10.dp, vertical = 7.dp),
                                        verticalAlignment = Alignment.CenterVertically,
                                        horizontalArrangement = Arrangement.spacedBy(6.dp),
                                    ) {
                                        Column(modifier = Modifier.weight(1f)) {
                                            Text(
                                                text = p.addr,
                                                style = MaterialTheme.typography.bodySmall,
                                                fontFamily = FontFamily.Monospace,
                                                maxLines = 1,
                                            )
                                            Text(
                                                text = p.client.ifBlank { "BitTorrent" } + if (p.marks.isNotBlank()) " • ${p.marks.uppercase(Locale.ROOT)}" else "",
                                                style = MaterialTheme.typography.labelSmall,
                                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                                maxLines = 1,
                                                overflow = TextOverflow.Ellipsis,
                                            )
                                        }
                                        Text(
                                            text = "${(p.have * 100).roundToInt()}%",
                                            style = MaterialTheme.typography.labelSmall,
                                            fontFamily = FontFamily.Monospace,
                                        )
                                        Text(
                                            text = "↓ ${formatSpeed(p.down, str)}",
                                            style = MaterialTheme.typography.labelSmall,
                                            fontFamily = FontFamily.Monospace,
                                            color = Color(0xFF10B981),
                                        )
                                    }
                                }
                            }
                        }
                    }

                    3 -> {
                        if (d.logs.isEmpty()) {
                            Text(str.noLogs, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        } else {
                            d.logs.takeLast(60).forEach { log ->
                                Text(
                                    text = "[${log.time}] ${log.message}",
                                    style = MaterialTheme.typography.bodySmall,
                                    fontFamily = FontFamily.Monospace,
                                    fontSize = 11.sp,
                                )
                            }
                        }
                    }
                }
            } else {
                if (d.segments.isNotEmpty()) {
                    HorizontalDivider(color = spec.scheme.outlineVariant)
                    Text("${str.segmentsHeader} (${d.segments.size})", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                    d.segments.forEachIndexed { segIdx, seg ->
                        val segTotal = (seg.end - seg.start + 1L).coerceAtLeast(1L)
                        val segDone = (seg.pos - seg.start).coerceIn(0L, segTotal)
                        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.SpaceBetween,
                            ) {
                                Text("#${segIdx + 1}", style = MaterialTheme.typography.labelSmall)
                                Text("${formatBytes(segDone, str)} / ${formatBytes(segTotal, str)}", style = MaterialTheme.typography.labelSmall)
                            }
                            LinearProgressIndicator(
                                progress = { if (segTotal <= 1L && item.status == "completed") 1f else seg.fraction },
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .height(4.dp)
                                    .clip(RoundedCornerShape(2.dp)),
                            )
                        }
                    }
                }

                HorizontalDivider(color = spec.scheme.outlineVariant)
                Text(str.logsHeader, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                if (d.logs.isEmpty()) {
                    Text(str.noLogs, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                } else {
                    d.logs.takeLast(60).forEach { log ->
                        Text(
                            text = "[${log.time}] ${log.message}",
                            style = MaterialTheme.typography.bodySmall,
                            fontFamily = FontFamily.Monospace,
                            fontSize = 11.sp,
                        )
                    }
                }
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
private fun DetailMetricBox(
    label: String,
    value: String,
    spec: GlassThemeSpec,
    modifier: Modifier = Modifier,
) {
    Surface(
        shape = RoundedCornerShape(12.dp),
        color = spec.scheme.surfaceVariant.copy(alpha = 0.55f),
        border = BorderStroke(1.dp, spec.scheme.outlineVariant),
        modifier = modifier,
    ) {
        Column(modifier = Modifier.padding(horizontal = 12.dp, vertical = 8.dp)) {
            Text(label, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            Text(value, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
        }
    }
}

private fun DownloadItem.isTorrentItem(): Boolean =
    kind.equals("torrent", ignoreCase = true) ||
        category.equals("torrent", ignoreCase = true) ||
        url.startsWith("magnet:", ignoreCase = true) ||
        name.endsWith(".torrent", ignoreCase = true)

private fun DownloadItem.isStreamItem(): Boolean =
    kind.lowercase(Locale.ROOT) in listOf("hls", "dash", "stream")

private fun DownloadItem.isVideoItem(): Boolean =
    isStreamItem() ||
        category.equals("video", ignoreCase = true) ||
        name.substringAfterLast('.', "").lowercase(Locale.ROOT) in listOf("mp4", "mkv", "webm", "mov", "avi", "m3u8")

private fun localizedStatus(status: String, str: MobileStrings): String = when (status) {
    "queued" -> str.statusQueued
    "connecting" -> str.statusConnecting
    "downloading" -> str.statusDownloading
    "paused" -> str.statusPaused
    "completed" -> str.statusCompleted
    "error" -> str.statusError
    else -> status
}

private fun extractDownloadUrlFromText(text: String): String {
    if (text.isBlank()) return ""
    val match = Regex("""(?:https?://|ftp://|magnet:\?)[^\s"'<>]+""", RegexOption.IGNORE_CASE).find(text)
    return match?.value?.trim()?.trimEnd('.', ',', ';', ')') ?: text.trim()
}

private fun readClipboardUrl(context: Context): String = runCatching {
    val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as? ClipboardManager ?: return ""
    val clip = cm.primaryClip ?: return ""
    if (clip.itemCount <= 0) return ""
    val txt = clip.getItemAt(0)?.coerceToText(context)?.toString()?.trim().orEmpty()
    if (txt.startsWith("http://", true) || txt.startsWith("https://", true) || txt.startsWith("magnet:", true)) {
        txt.lineSequence().firstOrNull()?.trim().orEmpty()
    } else {
        ""
    }
}.getOrDefault("")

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

private fun formatBytes(bytes: Long, str: MobileStrings): String = when {
    bytes >= 1024L * 1024L * 1024L -> String.format(Locale.US, "%.2f %s", bytes / (1024.0 * 1024.0 * 1024.0), str.unitGB)
    bytes >= 1024L * 1024L -> String.format(Locale.US, "%.2f %s", bytes / (1024.0 * 1024.0), str.unitMB)
    bytes >= 1024L -> String.format(Locale.US, "%.1f %s", bytes / 1024.0, str.unitKB)
    else -> "$bytes ${str.unitB}"
}

private fun formatSpeed(bps: Double, str: MobileStrings): String = when {
    bps >= 1024.0 * 1024.0 -> String.format(Locale.US, "%.2f %s/s", bps / (1024.0 * 1024.0), str.unitMB)
    bps >= 1024.0 -> String.format(Locale.US, "%.1f %s/s", bps / 1024.0, str.unitKB)
    else -> String.format(Locale.US, "%.0f %s/s", bps, str.unitB)
}

private fun formatDuration(secs: Long): String {
    val h = secs / 3600
    val m = (secs % 3600) / 60
    val s = secs % 60
    return if (h > 0) String.format(Locale.US, "%d:%02d:%02d", h, m, s) else String.format(Locale.US, "%02d:%02d", m, s)
}

private fun isInternalChangelogText(line: String): Boolean {
    val low = line.lowercase(Locale.ROOT)
    return low.contains("agents.md") ||
        low.contains("manager.loop") ||
        low.contains("ci.yml") ||
        low.contains("release.yml") ||
        low.contains("shellexecutew") ||
        low.contains("gfx.") ||
        low.contains("ui.c")
}

private fun parseReleaseNotesForLang(body: String, fallbackName: String, isRu: Boolean): List<String> {
    val en = mutableListOf<String>()
    val ru = mutableListOf<String>()
    var mode = ""
    for (raw in body.split("\n")) {
        val line = raw.trim()
        if (line.isBlank()) continue
        val low = line.lowercase(Locale.ROOT)
        if (low.startsWith("## ") || low.startsWith("### ")) {
            mode = when {
                low.contains("english") -> "en"
                low.contains("русский") || low.contains("russian") -> "ru"
                else -> ""
            }
            continue
        }
        if (mode.isEmpty()) continue
        val item = line.removePrefix("-").removePrefix("*").removePrefix("•").trim()
        if (item.isBlank() || isInternalChangelogText(item) || item.lowercase(Locale.ROOT).contains("full changelog")) {
            continue
        }
        if (mode == "en") en.add(item) else ru.add(item)
    }
    val chosen = if (isRu) {
        if (ru.isNotEmpty()) ru else en
    } else {
        if (en.isNotEmpty()) en else ru
    }
    if (chosen.isEmpty() && fallbackName.isNotBlank() && !fallbackName.startsWith("v")) {
        return listOf(fallbackName)
    }
    return chosen
}

private fun fetchRemoteChangelogEntries(isRu: Boolean): List<Triple<String, String, List<String>>> = runCatching {
    val conn = (URL("https://api.github.com/repos/jusix08062004/VivaZipline/releases?per_page=30").openConnection() as HttpURLConnection).apply {
        connectTimeout = 8000
        readTimeout = 8000
        setRequestProperty("Accept", "application/vnd.github+json")
        setRequestProperty("User-Agent", "VivaZipline-Android")
    }
    try {
        if (conn.responseCode !in 200..299) return emptyList()
        val bodyText = conn.inputStream.bufferedReader().use { it.readText() }
        val arr = JSONArray(bodyText)
        val out = mutableListOf<Triple<String, String, List<String>>>()
        for (i in 0 until arr.length()) {
            val obj = arr.optJSONObject(i) ?: continue
            if (obj.optBoolean("draft") || obj.optBoolean("prerelease")) continue
            val tag = obj.optString("tag_name").trim()
            if (tag.isBlank()) continue
            val date = obj.optString("published_at").take(10)
            val name = obj.optString("name").trim()
            val body = obj.optString("body")
            val items = parseReleaseNotesForLang(body, name, isRu)
            if (items.isNotEmpty()) {
                out.add(Triple(tag, date, items))
            }
        }
        out
    } finally {
        conn.disconnect()
    }
}.getOrDefault(emptyList())

@Composable
private fun MiddleEllipsisFileName(
    text: String,
    style: TextStyle,
    color: Color = Color.Unspecified,
    fontWeight: FontWeight? = null,
    modifier: Modifier = Modifier,
) {
    val measurer = rememberTextMeasurer()
    val effectiveStyle = if (fontWeight != null) style.copy(fontWeight = fontWeight) else style
    BoxWithConstraints(modifier = modifier) {
        val maxPx = constraints.maxWidth
        val display = remember(text, maxPx, effectiveStyle) {
            if (maxPx <= 0 || text.isEmpty()) {
                text
            } else if (measurer.measure(text, effectiveStyle, maxLines = 1).size.width <= maxPx) {
                text
            } else {
                val dot = text.lastIndexOf('.')
                val extLen = if (dot > 0 && text.length - dot <= 12) text.length - dot else 0
                val tailTarget = (extLen + 5).coerceAtLeast(10).coerceAtMost((text.length / 2).coerceAtLeast(extLen))
                val tail = if (tailTarget < text.length) text.substring(text.length - tailTarget) else text
                var lo = 1
                var hi = (text.length - tailTarget - 1).coerceAtLeast(1)
                var best = text
                while (lo <= hi) {
                    val mid = (lo + hi) / 2
                    val cand = text.substring(0, mid) + "..." + tail
                    val w = measurer.measure(cand, effectiveStyle, maxLines = 1).size.width
                    if (w <= maxPx) {
                        best = cand
                        lo = mid + 1
                    } else {
                        hi = mid - 1
                    }
                }
                if (best == text && text.length > 6) {
                    text.take(4) + "..." + tail.takeLast(6.coerceAtMost(tail.length))
                } else {
                    best
                }
            }
        }
        Text(
            text = display,
            style = effectiveStyle,
            color = color,
            maxLines = 1,
            softWrap = false,
            overflow = TextOverflow.Clip,
        )
    }
}
