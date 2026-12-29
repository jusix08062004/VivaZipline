package dev.vivazipline.app

import androidx.annotation.DrawableRes
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.unit.dp

/**
 * Renders the 4:3 flag rasterized from lipis/flag-icons SVGs for each supported language.
 */
@Composable
fun LanguageFlag(code: String, modifier: Modifier = Modifier) {
    Surface(
        shape = RoundedCornerShape(4.dp),
        border = BorderStroke(0.75.dp, MaterialTheme.colorScheme.outline.copy(alpha = 0.65f)),
        color = Color.Transparent,
        modifier = modifier.size(width = 28.dp, height = 21.dp),
    ) {
        Image(
            painter = painterResource(id = flagDrawableRes(code)),
            contentDescription = null,
            contentScale = ContentScale.Crop,
            modifier = Modifier.fillMaxSize(),
        )
    }
}

@DrawableRes
private fun flagDrawableRes(code: String): Int = when (code.lowercase()) {
    "ru" -> R.drawable.flag_ru
    "en" -> R.drawable.flag_en
    "uz" -> R.drawable.flag_uz
    "tk" -> R.drawable.flag_tk
    "tt" -> R.drawable.flag_tt
    "kk" -> R.drawable.flag_kk
    "ky" -> R.drawable.flag_ky
    "az" -> R.drawable.flag_az
    "tr" -> R.drawable.flag_tr
    "uk" -> R.drawable.flag_uk
    "be" -> R.drawable.flag_be
    "de" -> R.drawable.flag_de
    "fr" -> R.drawable.flag_fr
    "es" -> R.drawable.flag_es
    "pt" -> R.drawable.flag_pt
    "it" -> R.drawable.flag_it
    "pl" -> R.drawable.flag_pl
    "zh" -> R.drawable.flag_zh
    "ja" -> R.drawable.flag_ja
    "ko" -> R.drawable.flag_ko
    "ar" -> R.drawable.flag_ar
    "hi" -> R.drawable.flag_hi
    "fa" -> R.drawable.flag_fa
    "id" -> R.drawable.flag_id
    else -> R.drawable.flag_en
}
