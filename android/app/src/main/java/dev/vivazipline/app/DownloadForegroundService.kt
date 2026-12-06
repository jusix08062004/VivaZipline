package dev.vivazipline.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import androidx.core.app.NotificationCompat
import androidx.core.content.ContextCompat
import dev.vivazipline.engine.ZiplineEngine
import java.util.Locale

class DownloadForegroundService : Service() {

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_PAUSE_ALL) {
            Thread {
                ZiplineEngine.pauseAll()
                stopSelf()
            }.start()
            return START_NOT_STICKY
        }

        ensureChannel()
        val active = intent?.getIntExtra(EXTRA_ACTIVE, 0) ?: 0
        val speedBps = intent?.getDoubleExtra(EXTRA_SPEED, 0.0) ?: 0.0
        val notif = buildNotification(active, speedBps)

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            startForeground(
                NOTIFICATION_ID,
                notif,
                ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC,
            )
        } else {
            startForeground(NOTIFICATION_ID, notif)
        }

        if (active <= 0 && intent?.action == ACTION_STOP_IDLE) {
            stopForeground(STOP_FOREGROUND_REMOVE)
            stopSelf()
        }
        return START_STICKY
    }

    private fun ensureChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val nm = getSystemService(NotificationManager::class.java)
            if (nm.getNotificationChannel(CHANNEL_ID) == null) {
                val ch = NotificationChannel(
                    CHANNEL_ID,
                    "VivaZipline Downloads",
                    NotificationManager.IMPORTANCE_LOW,
                ).apply {
                    description = "Active multi-connection downloads"
                    setShowBadge(false)
                }
                nm.createNotificationChannel(ch)
            }
        }
    }

    private fun buildNotification(active: Int, speedBps: Double): Notification {
        val openIntent = Intent(this, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
        }
        val openPending = PendingIntent.getActivity(
            this,
            0,
            openIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )

        val pauseIntent = Intent(this, DownloadForegroundService::class.java).apply {
            action = ACTION_PAUSE_ALL
        }
        val pausePending = PendingIntent.getService(
            this,
            1,
            pauseIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )

        val lang = runCatching { ZiplineEngine.settings().lang }.getOrDefault("ru")
        val str = mobileStrings(lang)

        val title = if (active > 0) {
            "${str.notifTitle} ($active)"
        } else {
            str.notifTitle
        }
        val body = if (active > 0) {
            formatSpeed(speedBps, str)
        } else {
            str.notifReady
        }

        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_stat_vivazipline)
            .setContentTitle(title)
            .setContentText(body)
            .setOngoing(active > 0)
            .setOnlyAlertOnce(true)
            .setContentIntent(openPending)
            .addAction(android.R.drawable.ic_media_pause, str.notifPauseAll, pausePending)
            .build()
    }

    private fun formatSpeed(bps: Double, str: MobileStrings): String = when {
        bps >= 1024.0 * 1024.0 -> String.format(Locale.US, "%.2f %s/s", bps / (1024.0 * 1024.0), str.unitMB)
        bps >= 1024.0 -> String.format(Locale.US, "%.1f %s/s", bps / 1024.0, str.unitKB)
        else -> String.format(Locale.US, "%.0f %s/s", bps, str.unitB)
    }

    companion object {
        private const val CHANNEL_ID = "vivazipline_downloads"
        private const val NOTIFICATION_ID = 1042
        private const val EXTRA_ACTIVE = "active"
        private const val EXTRA_SPEED = "speed"
        private const val ACTION_PAUSE_ALL = "dev.vivazipline.app.PAUSE_ALL"
        private const val ACTION_STOP_IDLE = "dev.vivazipline.app.STOP_IDLE"

        fun sync(context: Context, active: Int, speedBps: Double) {
            val intent = Intent(context, DownloadForegroundService::class.java).apply {
                putExtra(EXTRA_ACTIVE, active)
                putExtra(EXTRA_SPEED, speedBps)
                if (active <= 0) {
                    action = ACTION_STOP_IDLE
                }
            }
            if (active > 0) {
                ContextCompat.startForegroundService(context, intent)
            } else {
                context.stopService(Intent(context, DownloadForegroundService::class.java))
            }
        }
    }
}
