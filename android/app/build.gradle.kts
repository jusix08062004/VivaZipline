import java.io.File

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}

fun readVivaVersion(): String {
    val toml = rootProject.file("../viva.toml")
    if (toml.exists()) {
        val m = Regex("""^version\s*=\s*"([^"]+)"""", RegexOption.MULTILINE).find(toml.readText())
        if (m != null) return m.groupValues[1]
    }
    return "0.4.10"
}

val appVerName = readVivaVersion()
val appVerCode = run {
    val parts = appVerName.split(".").mapNotNull { it.toIntOrNull() }
    val maj = parts.getOrElse(0) { 0 }
    val min = parts.getOrElse(1) { 4 }
    val pat = parts.getOrElse(2) { 10 }
    maj * 10000 + min * 100 + pat
}

android {
    namespace = "dev.vivazipline.app"
    compileSdk = 35

    defaultConfig {
        applicationId = "dev.vivazipline.app"
        minSdk = 24
        targetSdk = 35
        versionCode = appVerCode.coerceAtLeast(1)
        versionName = appVerName
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
            signingConfig = signingConfigs.getByName("debug")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }

    buildFeatures {
        compose = true
    }

    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }
}

dependencies {
    implementation(project(":engine"))
    implementation("androidx.core:core-ktx:1.15.0")
    implementation("androidx.activity:activity-compose:1.9.3")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.7")

    implementation(platform("androidx.compose:compose-bom:2024.12.01"))
    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-extended")
}
