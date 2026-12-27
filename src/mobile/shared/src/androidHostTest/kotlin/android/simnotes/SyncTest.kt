package android.simnotes

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNotEquals
import kotlin.test.assertTrue
import kotlinx.coroutines.runBlocking

class SyncTest {
    private val milk = Note("m", "Milk")
    private val bread = Note("b", "Bread")
    private fun books(vararg notes: Note) = listOf(Notebook("shop", "Shopping", notes.toList()))

    @Test
    fun editsMergePerFieldAndPendingDeletesWin() {
        val merged = mergeBooks(
            books(milk, bread),
            books(milk.copy(text = "Tea")),
            books(milk.copy(text = "Coffee", isDone = true), bread.copy(isDone = true)),
        )
        assertEquals(books(milk.copy(text = "Tea", isDone = true)), merged)
    }

    @Test
    fun remoteDeletionOnlyRetainsEditedItemsAsFreshCopies() {
        val local = books(milk.copy(text = "Tea"), bread)
        for (remote in listOf(books(), emptyList())) {
            val copy = mergeBooks(books(milk, bread), local, remote).single().notes.single()
            assertEquals("Tea", copy.text)
            assertNotEquals(milk.id, copy.id)
        }
    }

    @Test
    fun legacyFileMergesOnFirstConnectAndRetriesTheSameSubmissionAfterRestart() = runBlocking {
        val disk = TestDisk()
        disk.write("""[{"id":"shop","name":"Shopping","notes":[{"id":"m","text":"Milk"}]}]""")
        val server = FakeServer("one", listOf(Notebook("other", "Other")))
        val original = NotesStore(disk)
        server.dropResponse = true
        runCatching { original.connect("url", server) }
        val reopened = NotesStore(disk)
        reopened.setDone("shop", "m", true)
        reopened.sync(server)
        assertEquals(server.requests.first(), server.requests[1])
        assertEquals(2, server.data.notebooks.size)
        assertEquals(listOf(milk.copy(isDone = true)), server.data.notebooks.single { it.id == "shop" }.notes)
        assertEquals(server.data.notebooks, NotesStore(disk).notebooks)
    }

    @Test
    fun restoredBackupCanUploadAfterOriginalInstallationAdvanced() = runBlocking {
        val disk = TestDisk()
        val original = NotesStore(disk)
        val server = FakeServer("one", books(milk))
        original.connect("url", server)
        original.addNote("shop", "Bread")
        original.sync(server)
        val backup = TestDisk().apply { write(requireNotNull(disk.read())) }
        original.setDone("shop", "m", true)
        original.sync(server)

        val restored = NotesStore(backup)
        restored.editNote("shop", "m", "Tea")
        restored.connect("url", server)
        assertEquals(milk.copy(text = "Tea", isDone = true), server.data.notebooks.single().notes.first())
        val reopened = NotesStore(backup)
        reopened.addNote("shop", "Apples")
        reopened.sync(server)
        assertEquals(listOf("Tea", "Bread", "Apples"), server.data.notebooks.single().notes.map(Note::text))
        assertEquals(server.data.notebooks, NotesStore(backup).notebooks)
    }

    @Test
    fun switchRequiresOldServerToSaveBeforeReplacingLocalData() = runBlocking {
        val disk = TestDisk()
        val store = NotesStore(disk)
        val old = FakeServer("old", books(milk, bread))
        val next = FakeServer("next", listOf(Notebook("private", "Private")))
        store.connect("url", old)
        store.deleteNote("shop", "m")
        old.offline = true
        assertTrue(runCatching { store.connect("next", next, old) }.isFailure)
        assertEquals(books(bread), NotesStore(disk).notebooks)
        old.offline = false
        store.connect("next", next, old)
        assertEquals(books(bread), old.data.notebooks)
        assertEquals(next.data.notebooks, NotesStore(disk).notebooks)
        assertTrue(next.requests.isEmpty())
        store.deleteAllNotebooks()
        assertTrue(NotesStore(disk).connection == null)
        assertTrue(next.data.notebooks.isNotEmpty())
    }

    @Test
    fun revisionConflictRebasesLocalTextOnRemoteCompletion() = runBlocking {
        val store = NotesStore(TestDisk())
        val server = FakeServer("one", books(milk))
        store.connect("url", server)
        store.editNote("shop", "m", "Tea")
        server.onSubmit = {
            server.onSubmit = {}
            server.data = server.data.copy(revision = 1, notebooks = books(milk.copy(isDone = true)))
            throw SyncConflict()
        }
        store.sync(server)
        assertEquals(books(milk.copy(text = "Tea", isDone = true)), server.data.notebooks)
    }

    @Test
    fun inaccessibleDestinationAndUnexpectedDatabasePreserveCurrentLibrary() = runBlocking {
        val store = NotesStore(TestDisk())
        val server = FakeServer("old", books(milk))
        store.connect("url", server)
        val other = FakeServer("other", emptyList())
        other.offline = true
        assertTrue(runCatching { store.connect("new", other, server) }.isFailure)
        other.offline = false
        assertTrue(runCatching { store.sync(other) }.isFailure)
        assertTrue(other.requests.isEmpty())
        assertEquals(books(milk), store.notebooks)
    }

    @Test
    fun editsDuringUploadSurviveAndAnOldResponseCannotUndoDeviceWipe() = runBlocking {
        val disk = TestDisk()
        val store = NotesStore(disk)
        val server = FakeServer("one", books(milk))
        store.connect("url", server)
        store.setDone("shop", "m", true)
        server.onSubmit = { store.editNote("shop", "m", "Tea") }
        store.sync(server)
        assertEquals(books(milk.copy(text = "Tea", isDone = true)), NotesStore(disk).notebooks)
        store.setDone("shop", "m", false)
        server.onSubmit = { store.deleteAllNotebooks() }
        runCatching { store.sync(server) }
        assertTrue(NotesStore(disk).notebooks.isEmpty())
    }

    private class TestDisk : NotesStorage {
        var data: String? = null
        override fun read() = data
        override fun write(contents: String) { data = contents }
    }

    private class FakeServer(id: String, books: List<Notebook>) : SyncServer {
        var data = Snapshot(id, 0, books)
        var offline = false
        var dropResponse = false
        var onSubmit: () -> Unit = {}
        val requests = mutableListOf<Submission>()
        private val accepted = mutableMapOf<String, Submission>()
        override suspend fun read(): Snapshot {
            check(!offline)
            return data
        }
        override suspend fun submit(request: Submission): Snapshot {
            check(!offline)
            requests.add(request)
            onSubmit()
            val last = accepted[request.clientId]
            if (request != last) {
                if (request.sequence != (last?.sequence ?: 0L) + 1 || request.revision != data.revision) {
                    throw SyncConflict()
                }
                accepted[request.clientId] = request
                data = data.copy(revision = data.revision + 1, notebooks = request.notebooks)
            }
            if (dropResponse) {
                dropResponse = false
                error("Lost reply")
            }
            return data
        }
    }
}
