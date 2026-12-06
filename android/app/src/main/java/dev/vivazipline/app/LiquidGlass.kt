package dev.vivazipline.app

import android.graphics.RenderEffect
import android.graphics.Shader
import android.os.Build
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.Surface
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.asComposeRenderEffect
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

data class GlassThemeSpec(
    val id: String,
    val dark: Boolean,
    val scheme: ColorScheme,
    val bgTop: Color,
    val bgBottom: Color,
    val orbPrimary: Color,
    val orbSecondary: Color,
    val glassFillTop: Color,
    val glassFillBottom: Color,
    val glassBorderTop: Color,
    val glassBorderBottom: Color,
)

fun resolveGlassTheme(id: String): GlassThemeSpec = when (id) {
    "dark" -> GlassThemeSpec(
        id = "dark",
        dark = true,
        scheme = darkColorScheme(
            primary = Color(0xFF38BDF8),
            onPrimary = Color(0xFF082F49),
            secondary = Color(0xFF818CF8),
            background = Color(0xFF090F1D),
            surface = Color(0xFF131D33),
            surfaceVariant = Color(0xFF1B2742),
        ),
        bgTop = Color(0xFF090F1D),
        bgBottom = Color(0xFF111C33),
        orbPrimary = Color(0xFF0EA5E9).copy(alpha = 0.28f),
        orbSecondary = Color(0xFF6366F1).copy(alpha = 0.24f),
        glassFillTop = Color(0xFF1E293B).copy(alpha = 0.72f),
        glassFillBottom = Color(0xFF0F172A).copy(alpha = 0.58f),
        glassBorderTop = Color.White.copy(alpha = 0.22f),
        glassBorderBottom = Color.White.copy(alpha = 0.06f),
    )

    "ocean" -> GlassThemeSpec(
        id = "ocean",
        dark = false,
        scheme = lightColorScheme(
            primary = Color(0xFF007A87),
            onPrimary = Color.White,
            secondary = Color(0xFF0284C7),
            background = Color(0xFFEAF4FB),
            surface = Color(0xFFF6FBFF),
            surfaceVariant = Color(0xFFDCEEFB),
        ),
        bgTop = Color(0xFFE5F2FC),
        bgBottom = Color(0xFFF2F9FF),
        orbPrimary = Color(0xFF007A87).copy(alpha = 0.22f),
        orbSecondary = Color(0xFF38BDF8).copy(alpha = 0.26f),
        glassFillTop = Color.White.copy(alpha = 0.78f),
        glassFillBottom = Color(0xFFF0F8FF).copy(alpha = 0.56f),
        glassBorderTop = Color.White.copy(alpha = 0.92f),
        glassBorderBottom = Color(0xFF0284C7).copy(alpha = 0.14f),
    )

    "emerald" -> GlassThemeSpec(
        id = "emerald",
        dark = true,
        scheme = darkColorScheme(
            primary = Color(0xFF10B981),
            onPrimary = Color(0xFF022C22),
            secondary = Color(0xFF2DD4BF),
            background = Color(0xFF061611),
            surface = Color(0xFF0E251D),
            surfaceVariant = Color(0xFF16352B),
        ),
        bgTop = Color(0xFF061611),
        bgBottom = Color(0xFF0D241C),
        orbPrimary = Color(0xFF10B981).copy(alpha = 0.28f),
        orbSecondary = Color(0xFF14B8A6).copy(alpha = 0.22f),
        glassFillTop = Color(0xFF133329).copy(alpha = 0.74f),
        glassFillBottom = Color(0xFF0A2019).copy(alpha = 0.60f),
        glassBorderTop = Color.White.copy(alpha = 0.20f),
        glassBorderBottom = Color(0xFF34D399).copy(alpha = 0.08f),
    )

    "sunset" -> GlassThemeSpec(
        id = "sunset",
        dark = true,
        scheme = darkColorScheme(
            primary = Color(0xFFFB7185),
            onPrimary = Color(0xFF4C0519),
            secondary = Color(0xFFF59E0B),
            background = Color(0xFF190C14),
            surface = Color(0xFF291420),
            surfaceVariant = Color(0xFF3A1D2E),
        ),
        bgTop = Color(0xFF190C14),
        bgBottom = Color(0xFF27131F),
        orbPrimary = Color(0xFFF43F5E).copy(alpha = 0.28f),
        orbSecondary = Color(0xFFF59E0B).copy(alpha = 0.22f),
        glassFillTop = Color(0xFF371C2C).copy(alpha = 0.72f),
        glassFillBottom = Color(0xFF22101B).copy(alpha = 0.58f),
        glassBorderTop = Color.White.copy(alpha = 0.20f),
        glassBorderBottom = Color(0xFFFB7185).copy(alpha = 0.08f),
    )

    "nord" -> GlassThemeSpec(
        id = "nord",
        dark = true,
        scheme = darkColorScheme(
            primary = Color(0xFF88C0D0),
            onPrimary = Color(0xFF1E242E),
            secondary = Color(0xFF81A1C1),
            background = Color(0xFF242933),
            surface = Color(0xFF2E3440),
            surfaceVariant = Color(0xFF3B4252),
        ),
        bgTop = Color(0xFF242933),
        bgBottom = Color(0xFF2E3440),
        orbPrimary = Color(0xFF88C0D0).copy(alpha = 0.24f),
        orbSecondary = Color(0xFF5E81AC).copy(alpha = 0.26f),
        glassFillTop = Color(0xFF3B4252).copy(alpha = 0.76f),
        glassFillBottom = Color(0xFF2E3440).copy(alpha = 0.60f),
        glassBorderTop = Color.White.copy(alpha = 0.22f),
        glassBorderBottom = Color(0xFF88C0D0).copy(alpha = 0.08f),
    )

    else -> GlassThemeSpec(
        id = "light",
        dark = false,
        scheme = lightColorScheme(
            primary = Color(0xFF007A87),
            onPrimary = Color.White,
            secondary = Color(0xFF0EA5E9),
            background = Color(0xFFF1F5F9),
            surface = Color(0xFFFFFFFF),
            surfaceVariant = Color(0xFFE2E8F0),
        ),
        bgTop = Color(0xFFEDF4FA),
        bgBottom = Color(0xFFF8FAFC),
        orbPrimary = Color(0xFF007A87).copy(alpha = 0.18f),
        orbSecondary = Color(0xFF38BDF8).copy(alpha = 0.22f),
        glassFillTop = Color.White.copy(alpha = 0.82f),
        glassFillBottom = Color(0xFFF8FAFC).copy(alpha = 0.64f),
        glassBorderTop = Color.White.copy(alpha = 0.95f),
        glassBorderBottom = Color(0xFF94A3B8).copy(alpha = 0.20f),
    )
}

@Composable
fun LiquidGlassBackdrop(
    spec: GlassThemeSpec,
    modifier: Modifier = Modifier,
    content: @Composable BoxScope.() -> Unit,
) {
    Box(
        modifier = modifier
            .fillMaxSize()
            .background(Brush.verticalGradient(listOf(spec.bgTop, spec.bgBottom))),
    ) {
        // Ambient blurred luminous blobs behind translucent glass surfaces
        Box(
            modifier = Modifier
                .fillMaxSize()
                .graphicsLayer {
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                        renderEffect = RenderEffect
                            .createBlurEffect(120f, 120f, Shader.TileMode.CLAMP)
                            .asComposeRenderEffect()
                    }
                },
        ) {
            Box(
                modifier = Modifier
                    .offset(x = (-60).dp, y = (-40).dp)
                    .size(260.dp)
                    .clip(CircleShape)
                    .background(
                        Brush.radialGradient(
                            listOf(spec.orbPrimary, spec.orbPrimary.copy(alpha = 0f)),
                        ),
                    ),
            )
            Box(
                modifier = Modifier
                    .offset(x = 180.dp, y = 260.dp)
                    .size(300.dp)
                    .clip(CircleShape)
                    .background(
                        Brush.radialGradient(
                            listOf(spec.orbSecondary, spec.orbSecondary.copy(alpha = 0f)),
                        ),
                    ),
            )
        }
        content()
    }
}

@Composable
fun LiquidGlassSurface(
    spec: GlassThemeSpec,
    modifier: Modifier = Modifier,
    shape: Shape = RoundedCornerShape(22.dp),
    elevation: Dp = 0.dp,
    content: @Composable ColumnScope.() -> Unit,
) {
    val fillBrush = Brush.verticalGradient(listOf(spec.glassFillTop, spec.glassFillBottom))
    val rimBrush = Brush.linearGradient(listOf(spec.glassBorderTop, spec.glassBorderBottom))

    Surface(
        modifier = modifier
            .clip(shape)
            .background(fillBrush)
            .border(BorderStroke(1.dp, rimBrush), shape),
        shape = shape,
        color = Color.Transparent,
        tonalElevation = elevation,
        shadowElevation = elevation,
    ) {
        Column(content = content)
    }
}
