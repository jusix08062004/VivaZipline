package dev.vivazipline.app

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp

/**
 * Renders a crisp colored vector flag for each of the 24 supported UI languages.
 */
@Composable
fun LanguageFlag(code: String, modifier: Modifier = Modifier) {
    Surface(
        shape = RoundedCornerShape(4.dp),
        border = BorderStroke(0.75.dp, MaterialTheme.colorScheme.outline.copy(alpha = 0.65f)),
        color = Color.Transparent,
        modifier = modifier.size(width = 28.dp, height = 20.dp),
    ) {
        Canvas(modifier = Modifier.fillMaxSize()) {
            val w = size.width
            val h = size.height

            fun rect(x: Float, y: Float, rw: Float, rh: Float, c: Color) {
                drawRect(color = c, topLeft = Offset(x * w, y * h), size = Size(rw * w, rh * h))
            }

            fun triH(c1: Color, c2: Color, c3: Color) {
                rect(0f, 0f, 1f, 0.34f, c1)
                rect(0f, 0.33f, 1f, 0.34f, c2)
                rect(0f, 0.66f, 1f, 0.34f, c3)
            }

            fun triV(c1: Color, c2: Color, c3: Color) {
                rect(0f, 0f, 0.34f, 1f, c1)
                rect(0.33f, 0f, 0.34f, 1f, c2)
                rect(0.66f, 0f, 0.34f, 1f, c3)
            }

            fun dot(cx: Float, cy: Float, r: Float, c: Color) {
                val radius = r * minOf(w, h)
                drawCircle(color = c, radius = radius, center = Offset(cx * w, cy * h))
            }

            val white = Color(0xFFFFFFFF)
            val black = Color(0xFF18181B)
            val red = Color(0xFFD92D20)
            val blue = Color(0xFF1D4ED8)
            val navy = Color(0xFF123180)
            val sky = Color(0xFF0EA5E9)
            val green = Color(0xFF16A34A)
            val darkGreen = Color(0xFF15803D)
            val yellow = Color(0xFFFACC15)
            val gold = Color(0xFFF59E0B)
            val saffron = Color(0xFFF97316)

            when (code.lowercase()) {
                "ru" -> triH(white, blue, red)
                "en" -> {
                    rect(0f, 0f, 1f, 1f, navy)
                    drawLine(white, Offset(0f, 0f), Offset(w, h), strokeWidth = h * 0.22f)
                    drawLine(white, Offset(w, 0f), Offset(0f, h), strokeWidth = h * 0.22f)
                    drawLine(red, Offset(0f, 0f), Offset(w, h), strokeWidth = h * 0.11f)
                    drawLine(red, Offset(w, 0f), Offset(0f, h), strokeWidth = h * 0.11f)
                    rect(0f, 0.35f, 1f, 0.30f, white)
                    rect(0.41f, 0f, 0.18f, 1f, white)
                    rect(0f, 0.41f, 1f, 0.18f, red)
                    rect(0.44f, 0f, 0.12f, 1f, red)
                }
                "uz" -> {
                    rect(0f, 0f, 1f, 0.31f, sky)
                    rect(0f, 0.31f, 1f, 0.04f, red)
                    rect(0f, 0.35f, 1f, 0.30f, white)
                    rect(0f, 0.65f, 1f, 0.04f, red)
                    rect(0f, 0.69f, 1f, 0.31f, green)
                    dot(0.18f, 0.16f, 0.10f, white)
                    dot(0.21f, 0.16f, 0.08f, sky)
                }
                "tk" -> {
                    rect(0f, 0f, 1f, 1f, darkGreen)
                    rect(0.10f, 0f, 0.14f, 1f, red)
                    rect(0.12f, 0.14f, 0.10f, 0.12f, gold)
                    rect(0.12f, 0.42f, 0.10f, 0.12f, gold)
                    rect(0.12f, 0.70f, 0.10f, 0.12f, gold)
                    dot(0.37f, 0.24f, 0.11f, white)
                    dot(0.40f, 0.24f, 0.09f, darkGreen)
                }
                "tt" -> {
                    rect(0f, 0f, 1f, 0.45f, green)
                    rect(0f, 0.45f, 1f, 0.10f, white)
                    rect(0f, 0.55f, 1f, 0.45f, red)
                }
                "kk" -> {
                    rect(0f, 0f, 1f, 1f, sky)
                    rect(0.06f, 0.08f, 0.07f, 0.84f, yellow)
                    dot(0.54f, 0.46f, 0.19f, yellow)
                }
                "ky" -> {
                    rect(0f, 0f, 1f, 1f, red)
                    dot(0.50f, 0.50f, 0.24f, yellow)
                    dot(0.50f, 0.50f, 0.14f, red)
                    rect(0.40f, 0.47f, 0.20f, 0.06f, yellow)
                    rect(0.48f, 0.38f, 0.04f, 0.24f, yellow)
                }
                "az" -> {
                    triH(sky, red, green)
                    dot(0.47f, 0.50f, 0.12f, white)
                    dot(0.50f, 0.50f, 0.09f, red)
                    dot(0.56f, 0.50f, 0.04f, white)
                }
                "tr" -> {
                    rect(0f, 0f, 1f, 1f, red)
                    dot(0.40f, 0.50f, 0.23f, white)
                    dot(0.45f, 0.50f, 0.18f, red)
                    dot(0.60f, 0.50f, 0.07f, white)
                }
                "uk" -> {
                    rect(0f, 0f, 1f, 0.50f, blue)
                    rect(0f, 0.50f, 1f, 0.50f, yellow)
                }
                "be" -> {
                    rect(0f, 0f, 1f, 0.66f, red)
                    rect(0f, 0.66f, 1f, 0.34f, green)
                    rect(0f, 0f, 0.16f, 1f, white)
                    for (row in 0..3) {
                        rect(0.03f, 0.08f + row * 0.24f, 0.10f, 0.12f, red)
                    }
                }
                "de" -> triH(black, red, gold)
                "fr" -> triV(navy, white, red)
                "es" -> {
                    rect(0f, 0f, 1f, 0.26f, red)
                    rect(0f, 0.26f, 1f, 0.48f, yellow)
                    rect(0f, 0.74f, 1f, 0.26f, red)
                    rect(0.24f, 0.38f, 0.11f, 0.24f, gold)
                }
                "pt" -> {
                    rect(0f, 0f, 0.40f, 1f, darkGreen)
                    rect(0.40f, 0f, 0.60f, 1f, red)
                    dot(0.40f, 0.50f, 0.18f, yellow)
                    dot(0.40f, 0.50f, 0.11f, red)
                }
                "it" -> triV(green, white, red)
                "pl" -> {
                    rect(0f, 0f, 1f, 0.50f, white)
                    rect(0f, 0.50f, 1f, 0.50f, red)
                }
                "zh" -> {
                    rect(0f, 0f, 1f, 1f, red)
                    dot(0.24f, 0.30f, 0.13f, yellow)
                    dot(0.40f, 0.17f, 0.045f, yellow)
                    dot(0.46f, 0.27f, 0.045f, yellow)
                    dot(0.45f, 0.39f, 0.045f, yellow)
                    dot(0.38f, 0.48f, 0.045f, yellow)
                }
                "ja" -> {
                    rect(0f, 0f, 1f, 1f, white)
                    dot(0.50f, 0.50f, 0.28f, red)
                }
                "ko" -> {
                    rect(0f, 0f, 1f, 1f, white)
                    dot(0.50f, 0.50f, 0.23f, blue)
                    drawArc(
                        color = red,
                        startAngle = 180f,
                        sweepAngle = 180f,
                        useCenter = true,
                        topLeft = Offset(w * 0.5f - minOf(w, h) * 0.23f, h * 0.5f - minOf(w, h) * 0.23f),
                        size = Size(minOf(w, h) * 0.46f, minOf(w, h) * 0.46f),
                    )
                    rect(0.14f, 0.18f, 0.12f, 0.10f, black)
                    rect(0.74f, 0.18f, 0.12f, 0.10f, black)
                    rect(0.14f, 0.72f, 0.12f, 0.10f, black)
                    rect(0.74f, 0.72f, 0.12f, 0.10f, black)
                }
                "ar" -> {
                    rect(0f, 0f, 1f, 1f, darkGreen)
                    rect(0.24f, 0.34f, 0.52f, 0.14f, white)
                    rect(0.26f, 0.60f, 0.48f, 0.09f, white)
                }
                "hi" -> {
                    triH(saffron, white, green)
                    dot(0.50f, 0.50f, 0.14f, navy)
                    dot(0.50f, 0.50f, 0.09f, white)
                    dot(0.50f, 0.50f, 0.04f, navy)
                }
                "fa" -> {
                    triH(green, white, red)
                    dot(0.50f, 0.50f, 0.11f, red)
                }
                "id" -> {
                    rect(0f, 0f, 1f, 0.50f, red)
                    rect(0f, 0.50f, 1f, 0.50f, white)
                }
                else -> rect(0f, 0f, 1f, 1f, Color.Gray)
            }
        }
    }
}
