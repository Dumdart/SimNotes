package android.simnotes

import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.nio.file.DirectoryIteratorException
import java.nio.file.Files
import java.nio.file.NoSuchFileException
import java.nio.file.StandardCopyOption.ATOMIC_MOVE
import java.nio.file.StandardCopyOption.REPLACE_EXISTING

internal class FileNotesStorage(private val file: File) : NotesStorage {
    private val directory = requireNotNull(file.absoluteFile.parentFile)

    override fun read(): String? = synchronized(storageLock) {
        try {
            removeAbandonedWrites()
            Files.newBufferedReader(file.toPath()).use { it.readText() }
        } catch (_: NoSuchFileException) {
            null
        } catch (error: IOException) {
            throw NotesStorageException("Unable to read notebooks", error)
        }
    }

    override fun write(contents: String): Unit = synchronized(storageLock) {
        try {
            removeAbandonedWrites()
            val staged = File.createTempFile(stagingPrefix, stagingSuffix, directory)
            try {
                FileOutputStream(staged).use {
                    it.write(contents.encodeToByteArray())
                    it.fd.sync()
                }
                Files.move(staged.toPath(), file.toPath(), ATOMIC_MOVE, REPLACE_EXISTING)
            } finally {
                staged.delete()
            }
        } catch (error: IOException) {
            throw NotesStorageException("Unable to save notebooks", error)
        }
    }

    private fun removeAbandonedWrites() {
        try {
            Files.newDirectoryStream(directory.toPath(), "$stagingPrefix*$stagingSuffix").use { files ->
                for (staged in files) Files.deleteIfExists(staged)
            }
        } catch (error: DirectoryIteratorException) {
            throw error.cause ?: error
        }
    }

    private companion object {
        const val stagingPrefix = "notebooks-"
        const val stagingSuffix = ".tmp"

        // A second storage instance must not remove a file that is still being written.
        val storageLock = Any()
    }
}
