import org.jetbrains.kotlin.gradle.dsl.JvmTarget

plugins {
    alias(libs.plugins.androidApplication)
    alias(libs.plugins.composeCompiler)
}

kotlin {
    compilerOptions {
        jvmTarget = JvmTarget.JVM_11
    }
}
dependencies {
    implementation(project(":shared"))

    implementation(libs.androidx.activity.compose)

    implementation(libs.compose.uiToolingPreview)
    debugImplementation(libs.compose.uiTooling)
}

android {
    namespace = "android.simnotes"
    compileSdk = libs.versions.android.compileSdk.get().toInt()

    defaultConfig {
        applicationId = "android.simnotes"
        minSdk = libs.versions.android.minSdk.get().toInt()
        targetSdk = libs.versions.android.targetSdk.get().toInt()
        versionCode = 1
        versionName = "1.0"
    }
    packaging {
        resources {
            merges += "/META-INF/{LICENSE,LICENSE.txt,NOTICE,NOTICE.txt,AL2.0,LGPL2.1}"
        }
    }
    val uploadStoreFile = providers.environmentVariable("SIMNOTES_UPLOAD_STORE_FILE").orNull
    val uploadStorePassword = providers.environmentVariable("SIMNOTES_UPLOAD_STORE_PASSWORD").orNull
    val uploadKeyAlias = providers.environmentVariable("SIMNOTES_UPLOAD_KEY_ALIAS").orNull
    val uploadKeyPassword = providers.environmentVariable("SIMNOTES_UPLOAD_KEY_PASSWORD").orNull
    val hasUploadSigning = listOf(uploadStoreFile, uploadStorePassword, uploadKeyAlias, uploadKeyPassword)
        .all { !it.isNullOrBlank() }
    signingConfigs {
        if (hasUploadSigning) {
            create("upload") {
                storeFile = file(uploadStoreFile!!)
                storePassword = uploadStorePassword
                keyAlias = uploadKeyAlias
                keyPassword = uploadKeyPassword
            }
        }
    }
    buildTypes {
        release {
            if (hasUploadSigning) signingConfig = signingConfigs.getByName("upload")
            isMinifyEnabled = false
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro"
            )
        }
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_11
        targetCompatibility = JavaVersion.VERSION_11
    }
    buildFeatures {
        compose = true
    }
}

val validateReleaseSigning by tasks.registering {
    group = "verification"
    description = "Require a private upload key before packaging a store release."
    val requiredVariables = listOf(
        "SIMNOTES_UPLOAD_STORE_FILE", "SIMNOTES_UPLOAD_STORE_PASSWORD",
        "SIMNOTES_UPLOAD_KEY_ALIAS", "SIMNOTES_UPLOAD_KEY_PASSWORD",
    )
    val missingVariables = requiredVariables.filter { providers.environmentVariable(it).orNull.isNullOrBlank() }
    doLast {
        check(missingVariables.isEmpty()) {
            "Release signing is not configured. Set: ${missingVariables.joinToString()}. See docs/store-release.md."
        }
    }
}

tasks.matching { it.name == "packageRelease" || it.name == "packageReleaseBundle" }.configureEach {
    dependsOn(validateReleaseSigning)
}
