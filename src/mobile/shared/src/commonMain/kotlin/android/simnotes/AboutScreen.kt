package android.simnotes

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.unit.dp
import androidx.navigationevent.NavigationEventInfo
import androidx.navigationevent.compose.NavigationBackHandler
import androidx.navigationevent.compose.rememberNavigationEventState
import simnotes.shared.generated.resources.Res

@Composable
internal fun AboutScreen(store: NotesStore?, onBack: () -> Unit) {
    var document by rememberSaveable { mutableStateOf<String?>(null) }
    var confirmDelete by rememberSaveable { mutableStateOf(false) }
    var message by remember { mutableStateOf<String?>(null) }
    val uriHandler = LocalUriHandler.current

    fun goBack() {
        if (document != null) document = null else onBack()
    }

    NavigationBackHandler(
        state = rememberNavigationEventState(NavigationEventInfo.None),
        isBackEnabled = true,
        onBackCompleted = ::goBack,
    )

    Column(Modifier.fillMaxSize().safeDrawingPadding()) {
        AppBar(backLabel = if (document == null) "Notebooks" else "About & privacy", onBack = ::goBack)
        if (document != null) {
            LegalDocument(document!!)
        } else {
            Column(
                Modifier.verticalScroll(rememberScrollState()).padding(24.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                Text("About SimNotes", style = MaterialTheme.typography.headlineLarge)
                Text("A quiet place for your notes.")
                Text("Your notebooks are saved on this device. SimNotes has no account, ads, analytics, or sync service. Your device's backup settings may include your notes.")
                for ((title, file) in listOf(
                    "Privacy policy" to "privacy_policy.txt",
                    "Terms of use" to "terms_of_use.txt",
                    "Support" to "support.txt",
                    "Open-source licenses" to "third_party_notices.txt",
                    "Comic Neue font license" to "comic_neue_ofl.txt",
                )) {
                    OutlinedButton(
                        onClick = { document = file },
                        modifier = Modifier.fillMaxWidth().heightIn(min = 48.dp),
                    ) { Text(title) }
                }
                TextButton(onClick = {
                    try {
                        uriHandler.openUri("https://github.com/Dumdart/SimNotes/issues")
                    } catch (_: IllegalArgumentException) {
                        message = "No browser is available. Read Support for the contact address."
                    }
                }) { Text("Open support website") }
                Text("Your data", style = MaterialTheme.typography.titleLarge)
                Text("Deleting removes every notebook, including notes in Done. Copies in device backups are managed separately in your device settings.")
                OutlinedButton(
                    onClick = { message = null; confirmDelete = true },
                    enabled = store != null && store.notebooks.isNotEmpty(),
                    colors = ButtonDefaults.outlinedButtonColors(contentColor = MaterialTheme.colorScheme.error),
                    modifier = Modifier.heightIn(min = 48.dp),
                ) { Text("Delete all notes") }
                message?.let { Text(it) }
            }
        }
    }

    if (confirmDelete && store != null) {
        AlertDialog(
            onDismissRequest = { confirmDelete = false },
            title = { Text("Delete all notes?") },
            text = { Text("Every notebook and note on this device will be deleted, including Done notes. This cannot be undone. Device backups are not deleted.") },
            confirmButton = {
                TextButton(onClick = {
                    try {
                        store.deleteAllNotebooks()
                        confirmDelete = false
                        message = "All notes on this device were deleted."
                    } catch (_: NotesStorageException) {
                        confirmDelete = false
                        message = "Couldn't delete notes on this device. Your notes have been kept."
                    }
                }) { Text("Delete everything", color = MaterialTheme.colorScheme.error) }
            },
            dismissButton = {
                TextButton(onClick = { confirmDelete = false }) { Text("Cancel") }
            },
        )
    }
}

@Composable
private fun LegalDocument(file: String) {
    val content by produceState<String?>(null, file) {
        value = Res.readBytes("files/$file").decodeToString().replace("\r\n", "\n")
    }
    SelectionContainer {
        Column(
            Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            content?.split("\n\n")?.forEachIndexed { index, paragraph ->
                Text(
                    paragraph.trim(),
                    style = if (index == 0) MaterialTheme.typography.headlineSmall else MaterialTheme.typography.bodyLarge,
                )
            } ?: Text("Loading…")
        }
    }
}
