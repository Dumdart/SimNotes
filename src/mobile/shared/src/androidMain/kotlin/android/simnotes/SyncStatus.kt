package android.simnotes

import java.io.IOException
import javax.net.ssl.SSLException

internal enum class SyncStatus(val label: String, val explanation: String) {
    Unsynced("Not synced", "Changes are waiting to upload or sync failed."),
    Unverified("Server not reached", "No pending edits. Waiting to check the server."),
    Synced("Synced", "All changes are saved on the server."),
}

internal fun syncStatus(connection: Connection?, notebooks: List<Notebook>, lastResult: SyncStatus): SyncStatus? {
    if (connection?.enabled != true) return null
    if (connection.pending != null || connection.baseline.notebooks != notebooks) return SyncStatus.Unsynced
    return lastResult
}

internal fun syncFailure(error: Exception): SyncStatus = when (error) {
    is ServerError, is SSLException -> SyncStatus.Unsynced
    is IOException -> SyncStatus.Unverified
    else -> SyncStatus.Unsynced
}
