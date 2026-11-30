package android.simnotes

import java.nio.file.Files
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue

class FileNotesStorageAndroidTest {
    @Test
    fun reopensTheOnDiskNotebookFile() {
        val directory = Files.createTempDirectory("simnotes-test").toFile()
        try {
            verifyReopening { FileNotesStorage(directory.resolve(NotesFileName)) }
            verifyDeletingAll { FileNotesStorage(directory.resolve("delete-test.json")) }
        } finally {
            directory.resolve("delete-test.json").delete()
            directory.resolve(NotesFileName).delete()
            directory.delete()
        }
    }

    @Test
    fun reopeningDiscardsAnAbandonedFirstSave() {
        val directory = Files.createTempDirectory("simnotes-test").toFile()
        try {
            val staged = directory.resolve("notebooks-123.tmp")
            staged.writeText("""[{"id":"1","name":"Interrupted save"}]""")
            val otherFile = directory.resolve("other.tmp")
            otherFile.writeText("Unrelated data")

            val store = NotesStore(FileNotesStorage(directory.resolve(NotesFileName)))

            assertTrue(store.notebooks.isEmpty())
            assertFalse(staged.exists())
            assertEquals("Unrelated data", otherFile.readText())
        } finally {
            directory.deleteRecursively()
        }
    }

    @Test
    fun deletingAllRemovesAbandonedFilesBeforeReportingSuccess() {
        val directory = Files.createTempDirectory("simnotes-test").toFile()
        try {
            val file = directory.resolve(NotesFileName)
            val store = NotesStore(FileNotesStorage(file))
            store.createNotebook("Private")
            val staged = directory.resolve("notebooks-456.tmp")
            file.copyTo(staged)

            store.deleteAllNotebooks()

            assertFalse(staged.exists())
            assertTrue(NotesStore(FileNotesStorage(file)).notebooks.isEmpty())
        } finally {
            directory.deleteRecursively()
        }
    }
}
