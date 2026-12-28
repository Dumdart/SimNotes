package android.simnotes

import java.io.IOException
import javax.net.ssl.SSLHandshakeException
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class SyncStatusTest {
    private val books = listOf(Notebook("id", "Ideas"))
    private val saved = Connection("https://notes.example", Snapshot("server", 1, books), "client", "key")

    @Test
    fun onlyEnabledConnectionsShowAnIndicator() {
        assertNull(syncStatus(null, books, SyncStatus.Synced))
        assertNull(syncStatus(saved.copy(enabled = false), emptyList(), SyncStatus.Unsynced))
    }

    @Test
    fun anUnverifiedOrUnreachableServerIsYellowUntilRetrySucceeds() {
        assertEquals(SyncStatus.Unverified, syncStatus(saved, books, SyncStatus.Unverified))
        assertEquals(SyncStatus.Unverified, syncStatus(saved, books, syncFailure(IOException())))
        assertEquals(SyncStatus.Synced, syncStatus(saved, books, SyncStatus.Synced))
    }

    @Test
    fun changesAndUnacknowledgedSubmissionsTakePriorityOverReachability() {
        val submission = Submission("server", 1, "client", 1, emptyList())
        for (result in SyncStatus.entries) {
            assertEquals(SyncStatus.Unsynced, syncStatus(saved, emptyList(), result))
            assertEquals(SyncStatus.Unsynced, syncStatus(saved.copy(pending = submission), books, result))
        }
    }

    @Test
    fun errorsOtherThanConnectivityAreRedEvenWithNoLocalChanges() {
        for (error in listOf(ServerError("Unauthorized"), SSLHandshakeException("Invalid certificate"),
            SyncConflict(), NotesStorageException("Write failed"), IllegalArgumentException())) {
            assertEquals(SyncStatus.Unsynced, syncStatus(saved, books, syncFailure(error)))
        }
    }
}
