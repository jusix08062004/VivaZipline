package dev.vivazipline.app

import android.graphics.Picture
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.drawIntoCanvas
import androidx.compose.ui.graphics.nativeCanvas
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.caverock.androidsvg.SVG

/**
 * Renders the unmodified 4:3 SVG vector flag from assets/flags/{code}.svg (lipis/flag-icons).
 */
@Composable
fun LanguageFlag(code: String, modifier: Modifier = Modifier) {
    val context = LocalContext.current
    val normCode = code.lowercase()
    val picture: Picture? = remember(normCode) {
        runCatching {
            context.assets.open("flags/$normCode.svg").use { stream ->
                val svg = SVG.getFromInputStream(stream)
                svg.documentWidth = 640f
                svg.documentHeight = 480f
                svg.renderToPicture(640, 480)
            }
        }.getOrNull()
    }

    Surface(
        shape = RoundedCornerShape(4.dp),
        border = BorderStroke(0.75.dp, MaterialTheme.colorScheme.outline.copy(alpha = 0.65f)),
        color = Color.Transparent,
        modifier = modifier.size(width = 28.dp, height = 21.dp),
    ) {
        Canvas(modifier = Modifier.fillMaxSize()) {
            val pic = picture ?: return@Canvas
            drawIntoCanvas { canvas ->
                val nc = canvas.nativeCanvas
                nc.save()
                nc.scale(size.width / pic.width.toFloat(), size.height / pic.height.toFloat())
                nc.drawPicture(pic)
                nc.restore()
            }
        }
    }
}
