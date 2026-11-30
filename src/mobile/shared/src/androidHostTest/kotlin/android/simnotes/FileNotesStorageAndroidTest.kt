package android.simnotes

import java.nio.file.Files
import kotlin.test.Test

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
}
