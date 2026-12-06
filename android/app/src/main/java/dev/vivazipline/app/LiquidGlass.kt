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
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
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
            onSecondary = Color(0xFF0F172A),
            background = Color(0xFF090F1D),
            onBackground = Color(0xFFF1F5F9),
            surface = Color(0xFF131D33),
            onSurface = Color(0xFFF8FAFC),
            surfaceVariant = Color(0xFF1B2742),
            onSurfaceVariant = Color(0xFFCBD5E1),
            outline = Color(0xFF475569),
            outlineVariant = Color(0xFF334155),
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
            onSecondary = Color.White,
            background = Color(0xFFEAF4FB),
            onBackground = Color(0xFF0F172A),
            surface = Color(0xFFF6FBFF),
            onSurface = Color(0xFF0F172A),
            surfaceVariant = Color(0xFFDCEEFB),
            onSurfaceVariant = Color(0xFF475569),
            outline = Color(0xFF94A3B8),
            outlineVariant = Color(0xFFCBD5E1),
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
            onSecondary = Color(0xFF042F2E),
            background = Color(0xFF061611),
            onBackground = Color(0xFFECFDF5),
            surface = Color(0xFF0E251D),
            onSurface = Color(0xFFF0FDF4),
            surfaceVariant = Color(0xFF16352B),
            onSurfaceVariant = Color(0xFFA7F3D0),
            outline = Color(0xFF34D399).copy(alpha = 0.42f),
            outlineVariant = Color(0xFF1E4D3E),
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
            onSecondary = Color(0xFF451A03),
            background = Color(0xFF190C14),
            onBackground = Color(0xFFFFF1F2),
            surface = Color(0xFF291420),
            onSurface = Color(0xFFFFF5F6),
            surfaceVariant = Color(0xFF3A1D2E),
            onSurfaceVariant = Color(0xFFFBCFE8),
            outline = Color(0xFFFB7185).copy(alpha = 0.42f),
            outlineVariant = Color(0xFF4A253A),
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
            onSecondary = Color(0xFF1E242E),
            background = Color(0xFF242933),
            onBackground = Color(0xFFECEFF4),
            surface = Color(0xFF2E3440),
            onSurface = Color(0xFFECEFF4),
            surfaceVariant = Color(0xFF3B4252),
            onSurfaceVariant = Color(0xFFD8DEE9),
            outline = Color(0xFF4C566A),
            outlineVariant = Color(0xFF434C5E),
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
            onSecondary = Color.White,
            background = Color(0xFFF1F5F9),
            onBackground = Color(0xFF0F172A),
            surface = Color(0xFFFFFFFF),
            onSurface = Color(0xFF0F172A),
            surfaceVariant = Color(0xFFE2E8F0),
            onSurfaceVariant = Color(0xFF475569),
            outline = Color(0xFF94A3B8),
            outlineVariant = Color(0xFFCBD5E1),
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
        CompositionLocalProvider(LocalContentColor provides spec.scheme.onBackground) {
            content()
        }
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
        contentColor = spec.scheme.onSurface,
        tonalElevation = elevation,
        shadowElevation = elevation,
    ) {
        Column(content = content)
    }
}
