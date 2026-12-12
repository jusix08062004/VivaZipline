package dev.vivazipline.app

import android.graphics.RenderEffect
import android.graphics.Shader
import android.os.Build
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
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
import androidx.compose.material3.Surface
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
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
    val glassFrostedTint: Color,
    val glassSheenTop: Color,
    val glassBorderTop: Color,
    val glassBorderBottom: Color,
)

// Exact palettes derived strictly from internal/branding/themes.go & Viva's LightTheme/DarkTheme.
fun resolveGlassTheme(id: String): GlassThemeSpec = when (id) {
    "dark" -> GlassThemeSpec(
        id = "dark",
        dark = true,
        scheme = darkColorScheme(
            primary = Color(0xFF2B7FFF),
            onPrimary = Color(0xFFEFF6FF),
            secondary = Color(0xFF8EC5FF),
            onSecondary = Color(0xFF0A0A0A),
            background = Color(0xFF0A0A0A),
            onBackground = Color(0xFFFAFAFA),
            surface = Color(0xFF171717),
            onSurface = Color(0xFFFAFAFA),
            surfaceVariant = Color(0xFF262626),
            onSurfaceVariant = Color(0xFFA1A1A1),
            outline = Color(0xFF52525B),
            outlineVariant = Color(0xFF3F3F46),
            error = Color(0xFFFF6467),
            onError = Color.White,
        ),
        bgTop = Color(0xFF0A0A0A),
        bgBottom = Color(0xFF141414),
        orbPrimary = Color(0xFF193CB8).copy(alpha = 0.28f),
        orbSecondary = Color(0xFF2B7FFF).copy(alpha = 0.16f),
        glassFillTop = Color(0xFF1F1F1F).copy(alpha = 0.78f),
        glassFillBottom = Color(0xFF141414).copy(alpha = 0.70f),
        glassFrostedTint = Color.White.copy(alpha = 0.045f),
        glassSheenTop = Color.White.copy(alpha = 0.10f),
        glassBorderTop = Color.White.copy(alpha = 0.28f),
        glassBorderBottom = Color.White.copy(alpha = 0.18f),
    )

    "ocean" -> GlassThemeSpec(
        id = "ocean",
        dark = false,
        scheme = lightColorScheme(
            primary = Color(0xFF0284C7),
            onPrimary = Color.White,
            secondary = Color(0xFF0EA5E9),
            onSecondary = Color.White,
            background = Color(0xFFF0F6FC),
            onBackground = Color(0xFF0F1D2E),
            surface = Color(0xFFFAFDFF),
            onSurface = Color(0xFF0F1D2E),
            surfaceVariant = Color(0xFFE0ECF8),
            onSurfaceVariant = Color(0xFF475F7A),
            outline = Color(0xFF93C5FD),
            outlineVariant = Color(0xFFBFDBFE),
        ),
        bgTop = Color(0xFFE8F1FB),
        bgBottom = Color(0xFFF5FAFF),
        orbPrimary = Color(0xFF0284C7).copy(alpha = 0.20f),
        orbSecondary = Color(0xFF0EA5E9).copy(alpha = 0.18f),
        glassFillTop = Color(0xFFFAFDFF).copy(alpha = 0.84f),
        glassFillBottom = Color(0xFFEEF6FC).copy(alpha = 0.72f),
        glassFrostedTint = Color(0xFFE0F2FE).copy(alpha = 0.28f),
        glassSheenTop = Color.White.copy(alpha = 0.65f),
        glassBorderTop = Color(0xFF60A5FA).copy(alpha = 0.45f),
        glassBorderBottom = Color(0xFF0284C7).copy(alpha = 0.34f),
    )

    "emerald" -> GlassThemeSpec(
        id = "emerald",
        dark = true,
        scheme = darkColorScheme(
            primary = Color(0xFF10B981),
            onPrimary = Color(0xFF051C14),
            secondary = Color(0xFF34D399),
            onSecondary = Color(0xFF051C14),
            background = Color(0xFF0A1411),
            onBackground = Color(0xFFE8F7F0),
            surface = Color(0xFF101E19),
            onSurface = Color(0xFFE8F7F0),
            surfaceVariant = Color(0xFF182E26),
            onSurfaceVariant = Color(0xFF94B8A9),
            outline = Color(0xFF34D399).copy(alpha = 0.50f),
            outlineVariant = Color(0xFF285042),
        ),
        bgTop = Color(0xFF0A1411),
        bgBottom = Color(0xFF101E19),
        orbPrimary = Color(0xFF10B981).copy(alpha = 0.24f),
        orbSecondary = Color(0xFF34D399).copy(alpha = 0.15f),
        glassFillTop = Color(0xFF162922).copy(alpha = 0.80f),
        glassFillBottom = Color(0xFF0E1B16).copy(alpha = 0.68f),
        glassFrostedTint = Color(0xFF34D399).copy(alpha = 0.055f),
        glassSheenTop = Color(0xFFA7F3D0).copy(alpha = 0.11f),
        glassBorderTop = Color(0xFFA7F3D0).copy(alpha = 0.36f),
        glassBorderBottom = Color(0xFF34D399).copy(alpha = 0.32f),
    )

    "sunset" -> GlassThemeSpec(
        id = "sunset",
        dark = true,
        scheme = darkColorScheme(
            primary = Color(0xFFF97316),
            onPrimary = Color(0xFFFFFAF5),
            secondary = Color(0xFFFB923C),
            onSecondary = Color(0xFF16101A),
            background = Color(0xFF16101A),
            onBackground = Color(0xFFF8F0F4),
            surface = Color(0xFF201826),
            onSurface = Color(0xFFF8F0F4),
            surfaceVariant = Color(0xFF302338),
            onSurfaceVariant = Color(0xFFBEA5BC),
            outline = Color(0xFF7C5A8A),
            outlineVariant = Color(0xFF51385C),
        ),
        bgTop = Color(0xFF16101A),
        bgBottom = Color(0xFF201826),
        orbPrimary = Color(0xFFF97316).copy(alpha = 0.24f),
        orbSecondary = Color(0xFFFB923C).copy(alpha = 0.15f),
        glassFillTop = Color(0xFF2C2033).copy(alpha = 0.80f),
        glassFillBottom = Color(0xFF1B1420).copy(alpha = 0.68f),
        glassFrostedTint = Color(0xFFF97316).copy(alpha = 0.05f),
        glassSheenTop = Color(0xFFFED7AA).copy(alpha = 0.10f),
        glassBorderTop = Color(0xFFFDBA74).copy(alpha = 0.34f),
        glassBorderBottom = Color(0xFFC084FC).copy(alpha = 0.30f),
    )

    "nord" -> GlassThemeSpec(
        id = "nord",
        dark = true,
        scheme = darkColorScheme(
            primary = Color(0xFF88C0D0),
            onPrimary = Color(0xFF1C222C),
            secondary = Color(0xFF8FBCBB),
            onSecondary = Color(0xFF1C222C),
            background = Color(0xFF2E3440),
            onBackground = Color(0xFFECEFF4),
            surface = Color(0xFF3B4252),
            onSurface = Color(0xFFECEFF4),
            surfaceVariant = Color(0xFF434C5E),
            onSurfaceVariant = Color(0xFFCBD4E1),
            outline = Color(0xFF6E7A94),
            outlineVariant = Color(0xFF525C72),
            error = Color(0xFFBF616A),
            onError = Color.White,
        ),
        bgTop = Color(0xFF2E3440),
        bgBottom = Color(0xFF353C4A),
        orbPrimary = Color(0xFF88C0D0).copy(alpha = 0.22f),
        orbSecondary = Color(0xFF8FBCBB).copy(alpha = 0.16f),
        glassFillTop = Color(0xFF434C5E).copy(alpha = 0.82f),
        glassFillBottom = Color(0xFF3B4252).copy(alpha = 0.68f),
        glassFrostedTint = Color(0xFFE5E9F0).copy(alpha = 0.055f),
        glassSheenTop = Color(0xFFECEFF4).copy(alpha = 0.12f),
        glassBorderTop = Color(0xFFECEFF4).copy(alpha = 0.34f),
        glassBorderBottom = Color(0xFF88C0D0).copy(alpha = 0.34f),
    )

    else -> GlassThemeSpec(
        id = "light",
        dark = false,
        scheme = lightColorScheme(
            primary = Color(0xFF1447E6),
            onPrimary = Color(0xFFEFF6FF),
            secondary = Color(0xFF2B7FFF),
            onSecondary = Color.White,
            background = Color(0xFFFFFFFF),
            onBackground = Color(0xFF0A0A0A),
            surface = Color(0xFFFFFFFF),
            onSurface = Color(0xFF0A0A0A),
            surfaceVariant = Color(0xFFF5F5F5),
            onSurfaceVariant = Color(0xFF737373),
            outline = Color(0xFFCBD5E1),
            outlineVariant = Color(0xFFE2E8F0),
            error = Color(0xFFE7000B),
            onError = Color.White,
        ),
        bgTop = Color(0xFFF5F7FB),
        bgBottom = Color(0xFFFFFFFF),
        orbPrimary = Color(0xFF2B7FFF).copy(alpha = 0.16f),
        orbSecondary = Color(0xFF1447E6).copy(alpha = 0.12f),
        glassFillTop = Color.White.copy(alpha = 0.88f),
        glassFillBottom = Color(0xFFF7F7F7).copy(alpha = 0.78f),
        glassFrostedTint = Color(0xFFF5F5F5).copy(alpha = 0.35f),
        glassSheenTop = Color.White.copy(alpha = 0.72f),
        glassBorderTop = Color(0xFF94A3B8).copy(alpha = 0.48f),
        glassBorderBottom = Color(0xFFCBD5E1).copy(alpha = 0.90f),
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
        // Diffused matte-glass ambient glow field behind frosted surfaces
        Box(
            modifier = Modifier
                .fillMaxSize()
                .graphicsLayer {
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                        renderEffect = RenderEffect
                            .createBlurEffect(140f, 140f, Shader.TileMode.CLAMP)
                            .asComposeRenderEffect()
                    }
                },
        ) {
            Box(
                modifier = Modifier
                    .offset(x = (-70).dp, y = (-50).dp)
                    .size(280.dp)
                    .clip(CircleShape)
                    .background(
                        Brush.radialGradient(
                            listOf(spec.orbPrimary, spec.orbPrimary.copy(alpha = 0f)),
                        ),
                    ),
            )
            Box(
                modifier = Modifier
                    .offset(x = 170.dp, y = 260.dp)
                    .size(320.dp)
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
    val sheenBrush = Brush.verticalGradient(listOf(spec.glassSheenTop, Color.Transparent))
    val rimBrush = Brush.linearGradient(listOf(spec.glassBorderTop, spec.glassBorderBottom))

    Surface(
        modifier = modifier.clip(shape),
        shape = shape,
        color = Color.Transparent,
        contentColor = spec.scheme.onSurface,
        tonalElevation = elevation,
        shadowElevation = elevation,
    ) {
        Box {
            // Frosted matte under-layer (blurred highlights + subtle frost scattering)
            Box(
                modifier = Modifier
                    .matchParentSize()
                    .background(fillBrush)
                    .graphicsLayer {
                        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                            renderEffect = RenderEffect
                                .createBlurEffect(42f, 42f, Shader.TileMode.CLAMP)
                                .asComposeRenderEffect()
                        }
                    },
            ) {
                Canvas(modifier = Modifier.fillMaxSize()) {
                    drawRect(spec.glassFrostedTint)
                    drawCircle(
                        brush = Brush.radialGradient(
                            colors = listOf(spec.sheenGlowColor(), Color.Transparent),
                            center = Offset(size.width * 0.22f, size.height * 0.12f),
                            radius = maxOf(size.width, size.height) * 0.7f,
                        ),
                    )
                }
            }

            // Crisp top specular frost edge + outer refractive border
            Box(
                modifier = Modifier
                    .matchParentSize()
                    .background(sheenBrush)
                    .border(BorderStroke(1.dp, rimBrush), shape),
            )

            // Foreground content remains unblurred and high-contrast
            Column(content = content)
        }
    }
}

private fun GlassThemeSpec.sheenGlowColor(): Color =
    if (dark) Color.White.copy(alpha = 0.04f) else Color.White.copy(alpha = 0.42f)
