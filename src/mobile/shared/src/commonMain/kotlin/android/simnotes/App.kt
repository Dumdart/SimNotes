package android.simnotes

import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.listSaver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.navigationevent.NavigationEventInfo
import androidx.navigationevent.compose.NavigationBackHandler
import androidx.navigationevent.compose.rememberNavigationEventState
import org.jetbrains.compose.resources.painterResource
import kotlinx.coroutines.launch
import simnotes.shared.generated.resources.Res
import simnotes.shared.generated.resources.ic_back
import simnotes.shared.generated.resources.ic_info
import simnotes.shared.generated.resources.ic_more
import simnotes.shared.generated.resources.simnotes_logo

@Composable
fun App() {
    val store = rememberNotesStore().getOrNull()
    NotebookApp(store, store?.let { rememberServerMenu(it) })
}

@Composable
internal expect fun rememberServerMenu(store: NotesStore): ServerMenu?

internal interface ServerMenu {
    @Composable fun Settings(onBack: () -> Unit)
    @Composable fun Status()
}

@Composable
internal fun NotebookApp(store: NotesStore?, menu: ServerMenu?) {
    var showSettings by rememberSaveable { mutableStateOf(false) }
    var showAbout by rememberSaveable { mutableStateOf(false) }
    // Keep drafts across settings visits, but never restore them into a different server's library.
    val notebookState = key(store?.connection?.baseline?.serverId) { rememberSaveableStateHolder() }
    SimNotesTheme {
        Surface(modifier = Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
            if (showSettings && menu != null) {
                menu.Settings { showSettings = false }
            } else if (showAbout) {
                AboutScreen(store, onBack = { showAbout = false })
            } else if (store == null) {
                Column(Modifier.safeDrawingPadding()) {
                    AppBar(onAbout = { showAbout = true })
                    Text("Unable to open your notebooks.", Modifier.padding(24.dp))
                }
            } else {
                notebookState.SaveableStateProvider("notebooks") {
                    NotebooksApp(store, menu, onSettings = { showSettings = true }, onAbout = { showAbout = true })
                }
            }
        }
    }
}

// A sync can remove the note or its entire notebook while the sheet owns a draft.
private data class EditSession(val notebookId: String, val notebookName: String, val note: Note)

private val editSessionSaver = listSaver<EditSession?, String>(
    save = { session ->
        if (session == null) emptyList()
        else listOf(session.notebookId, session.notebookName, session.note.id, session.note.text)
    },
    restore = { (id, name, noteId, text) -> EditSession(id, name, Note(noteId, text)) },
)

@Composable
private fun NotebooksApp(store: NotesStore, menu: ServerMenu?, onSettings: () -> Unit, onAbout: () -> Unit) {
    var editing by rememberSaveable(stateSaver = editSessionSaver) { mutableStateOf<EditSession?>(null) }
    var notebookId by rememberSaveable { mutableStateOf<String?>(null) }
    var draft by rememberSaveable { mutableStateOf("") }
    var draftNotebookName by rememberSaveable { mutableStateOf<String?>(null) }
    var showDone by rememberSaveable { mutableStateOf(false) }
    var creating by rememberSaveable { mutableStateOf(false) }
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    val notebook = store.notebooks.firstOrNull { it.id == notebookId }
    val recoveryName = draftNotebookName?.takeIf { notebook == null }
    val onGrid = notebook == null && recoveryName == null

    fun clearDraft() {
        draft = ""
        draftNotebookName = null
    }

    fun save(change: () -> Unit): Boolean = try {
        change()
        true
    } catch (_: NotesStorageException) {
        scope.launch { snackbar.showSnackbar("Couldn't save changes on this device.") }
        false
    }

    fun saveNewNote(): Boolean {
        val id = notebookId ?: return false
        val name = notebook?.name ?: recoveryName ?: return false
        return save {
            notebookId = store.saveDraft(id, name, null, draft)
            showDone = false
            clearDraft()
        }
    }

    fun goBack() {
        focus.clearFocus()
        if (showDone) {
            showDone = false
        } else {
            clearDraft()
            notebookId = null
        }
    }

    NavigationBackHandler(
        state = rememberNavigationEventState(NavigationEventInfo.None),
        isBackEnabled = notebook != null,
        onBackCompleted = ::goBack,
    )

    Box(Modifier.fillMaxSize().safeDrawingPadding()) {
        Column(Modifier.fillMaxSize()) {
            AppBar(
                backLabel = when {
                    notebook == null -> null
                    showDone -> notebook.name
                    else -> "Notebooks"
                },
                onBack = ::goBack,
                status = { if (onGrid) menu?.Status() },
                onAbout = if (onGrid) onAbout else null,
                onSettings = if (onGrid && menu != null) onSettings else null,
            )
            if (recoveryName != null) {
                Text(
                    "This notebook was deleted. Save your draft in a new notebook named “$recoveryName”?",
                    Modifier.padding(24.dp),
                    maxLines = 3,
                    overflow = TextOverflow.Ellipsis,
                )
                NoteComposer(
                    composing = true,
                    text = draft,
                    onOpen = {},
                    onChange = { draft = it },
                    onSave = { saveNewNote() },
                    onCancel = {
                        notebookId = null
                        showDone = false
                        clearDraft()
                    },
                )
            } else if (notebook == null) {
                NotebookGrid(
                    notebooks = store.notebooks,
                    openNotebook = { notebookId = it },
                    createNotebook = { creating = true },
                )
            } else {
                key(notebook.id) {
                    NotebookDetail(
                        notebook = notebook,
                        store = store,
                        showDone = showDone,
                        draft = draft,
                        onDraftChange = { text ->
                            draft = text
                            draftNotebookName = notebook.name.takeIf { text.isNotBlank() }
                        },
                        saveNewNote = ::saveNewNote,
                        editNote = { editing = EditSession(notebook.id, notebook.name, it) },
                        openDone = {
                            focus.clearFocus()
                            showDone = true
                        },
                        save = ::save,
                    )
                }
            }
        }
        SnackbarHost(snackbar, Modifier.align(Alignment.BottomCenter))
    }

    editing?.let { session ->
        fun finishEdit(change: () -> Unit): Boolean {
            val saved = save(change)
            if (saved) editing = null
            return saved
        }

        EditNoteDialog(
            note = session.note,
            onDismiss = { editing = null },
            onSave = { text ->
                finishEdit {
                    notebookId = store.saveDraft(session.notebookId, session.notebookName, session.note.id, text)
                }
            },
            onDelete = { finishEdit { store.deleteNote(session.notebookId, session.note.id) } },
        )
    }

    if (creating) {
        NotebookNameDialog(
            onDismiss = { creating = false },
            onCreate = { name ->
                val saved = save { notebookId = store.createNotebook(name).id }
                if (saved) creating = false
                saved
            },
        )
    }
}

@Composable
internal fun AppBar(
    backLabel: String? = null,
    onBack: () -> Unit = {},
    onAbout: (() -> Unit)? = null,
    onSettings: (() -> Unit)? = null,
    status: @Composable () -> Unit = {},
) {
    Column {
        Row(
            modifier = Modifier.fillMaxWidth().heightIn(min = 64.dp).padding(horizontal = 16.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            if (backLabel == null) {
                Image(
                    painterResource(Res.drawable.simnotes_logo),
                    contentDescription = null,
                    modifier = Modifier.size(36.dp),
                )
                Text(
                    "SimNotes",
                    Modifier.weight(1f).padding(start = 8.dp),
                    style = MaterialTheme.typography.titleLarge,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            } else {
                TextButton(onClick = onBack, modifier = Modifier.heightIn(min = 48.dp)) {
                    NoteIcon(Res.drawable.ic_back, description = "Back")
                    Spacer(Modifier.size(8.dp))
                    Text(
                        backLabel,
                        style = MaterialTheme.typography.titleMedium,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
            if (onAbout != null) {
                status()
                IconButton(onClick = onAbout) {
                    NoteIcon(Res.drawable.ic_info, description = "About & privacy")
                }
                if (onSettings != null) {
                    IconButton(onClick = onSettings) {
                        NoteIcon(Res.drawable.ic_more, description = "Settings")
                    }
                }
            }
        }
        HorizontalDivider()
    }
}

@Composable
internal fun ScreenHeading(title: String, actions: @Composable () -> Unit = {}) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(start = 24.dp, end = 24.dp, top = 20.dp, bottom = 12.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(title, Modifier.weight(1f), style = MaterialTheme.typography.headlineLarge)
        actions()
    }
}
