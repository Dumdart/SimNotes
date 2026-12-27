package android.simnotes

import android.content.Context
import android.content.SharedPreferences
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import java.io.IOException
import kotlin.uuid.Uuid
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

@Composable
internal actual fun rememberServerMenu(store: NotesStore): ServerMenu? {
    val context = LocalContext.current.applicationContext
    val scope = rememberCoroutineScope()
    val menu = remember(store) {
        AndroidServerMenu(store, context.getSharedPreferences("server", Context.MODE_PRIVATE), scope)
    }
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    LaunchedEffect(menu, lifecycle) {
        lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) {
            launch {
                while (true) {
                    menu.refresh()
                    delay(30_000)
                }
            }
            snapshotFlow { store.notebooks }.collect {
                delay(500)
                if (store.connection?.baseline?.notebooks != store.notebooks) menu.refresh()
            }
        }
    }
    LaunchedEffect(store.connection?.credentialId) { menu.removeUnusedKeys() }
    return menu
}

private class AndroidServerMenu(
    private val store: NotesStore,
    private val keys: SharedPreferences,
    private val scope: CoroutineScope,
) : ServerMenu {
    private var busy by mutableStateOf(false)
    private var problem by mutableStateOf<String?>(null)
    private var synced by mutableStateOf(false)

    // The notebook file stores only a reference. Android backup rules exclude preferences.
    fun removeUnusedKeys() {
        val keep = store.connection?.credentialId
        val editor = keys.edit()
        keys.all.keys.filter { it != keep }.forEach { editor.remove(it) }
        editor.apply()
    }

    private fun server(connection: Connection): HttpSyncServer {
        val key = keys.getString(connection.credentialId, null)
            ?: throw ServerError("Reconnect in server settings.")
        return HttpSyncServer(connection.url, key)
    }

    private suspend fun runSync(action: suspend () -> Unit) {
        if (busy) return
        busy = true
        problem = null
        try {
            action()
            synced = true
        } catch (cancelled: CancellationException) {
            throw cancelled
        } catch (failure: Exception) {
            problem = when (failure) {
                is ServerError -> failure.reason
                is NotesStorageException -> "Couldn’t save changes on this device."
                is IOException -> "Offline. Changes stay on this device."
                is SyncConflict -> "The server changed. Retry sync."
                else -> "Check the server address and response."
            }
        } finally {
            busy = false
        }
    }

    suspend fun refresh() {
        val connection = store.connection ?: return
        if (connection.enabled) runSync { store.sync(server(connection)) }
    }

    @Composable
    override fun Settings(onBack: () -> Unit) {
        val saved = store.connection
        ServerSettings(
            savedUrl = saved?.url.orEmpty(),
            savedKey = saved?.let { keys.getString(it.credentialId, null) }.orEmpty(),
            connected = saved?.enabled == true,
            busy = busy,
            status = problem ?: if (synced && saved?.enabled == true) "Synced" else null,
            onConnect = { url, key ->
                scope.launch {
                    runSync {
                        val id = Uuid.random().toString()
                        if (!keys.edit().putString(id, key).commit()) throw NotesStorageException("Key save failed")
                        try {
                            val previous = saved?.takeIf { it.url != url }?.let { server(it) }
                            store.connect(url, HttpSyncServer(url, key), previous, id)
                        } finally {
                            removeUnusedKeys()
                        }
                    }
                }
            },
            onDisable = {
                if (saved != null) {
                    try {
                        store.persist(store.notebooks, saved.copy(enabled = false))
                        problem = null
                        synced = false
                    } catch (_: NotesStorageException) {
                        problem = "Couldn’t disable sync. Try again."
                    }
                }
            },
            onBack = onBack,
        )
    }

    @Composable
    override fun Status(onSettings: () -> Unit) {
        val saved = store.connection ?: return
        if (!saved.enabled) return
        val pending = saved.pending != null || saved.baseline.notebooks != store.notebooks
        val label = when {
            busy -> "Syncing…"
            problem != null -> "Sync failed"
            pending -> "Saved on this device"
            synced -> "Synced"
            else -> "Waiting to sync"
        }
        Column(Modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 4.dp)) {
            Text(label, style = MaterialTheme.typography.labelLarge)
            problem?.let {
                Text(it, style = MaterialTheme.typography.bodyMedium)
                Row(verticalAlignment = Alignment.CenterVertically) {
                    TextButton(onClick = { scope.launch { refresh() } }) { Text("Retry sync") }
                    TextButton(onClick = onSettings) { Text("Server settings") }
                }
            }
        }
    }
}
