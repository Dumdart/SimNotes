package android.simnotes

import kotlin.uuid.Uuid
import kotlinx.serialization.Serializable

@Serializable
internal data class Library(val notebooks: List<Notebook>, val connection: Connection?)

@Serializable
internal data class Snapshot(val serverId: String, val revision: Long, val notebooks: List<Notebook>)

@Serializable
internal data class Submission(
    val serverId: String,
    val revision: Long,
    val clientId: String,
    val sequence: Long,
    val notebooks: List<Notebook>,
)

@Serializable
internal data class Connection(
    val url: String,
    val baseline: Snapshot,
    val clientId: String,
    val credentialId: String,
    val enabled: Boolean = true,
    val sequence: Long = 0,
    val pending: Submission? = null,
)

internal interface SyncServer {
    suspend fun read(): Snapshot
    suspend fun submit(request: Submission): Snapshot
}

internal class SyncConflict : Exception()

internal suspend fun NotesStore.connect(
    url: String,
    server: SyncServer,
    previous: SyncServer? = null,
    credentialId: String = "",
) {
    val old = connection
    val remote = server.read()
    check(connection === old)
    when {
        old == null -> {
            val first = Connection(url, remote, Uuid.random().toString(), credentialId)
            persist(mergeBooks(emptyList(), notebooks, remote.notebooks), first)
        }
        remote.serverId == old.baseline.serverId -> {
            persist(notebooks, old.copy(url = url, credentialId = credentialId, enabled = true))
        }
        else -> {
            // A replacement database at the same address must never receive the old library.
            check(old.url != url)
            sync(requireNotNull(previous))
            val saved = requireNotNull(connection)
            check(saved.pending == null && saved.baseline.notebooks == notebooks)
            persist(remote.notebooks, Connection(url, remote, Uuid.random().toString(), credentialId))
            return
        }
    }
    sync(server, remote)
}

// Own one submission at a time. A timeout leaves the exact request on disk;
// an edit while waiting is rebased onto the acknowledgement before the next send.
internal suspend fun NotesStore.sync(server: SyncServer, initial: Snapshot? = null) {
    var fetched = initial
    repeat(5) {
        var current = requireNotNull(connection)
        if (current.pending == null) {
            val remote = fetched ?: server.read()
            check(connection === current && remote.serverId == current.baseline.serverId)
            val merged = mergeBooks(current.baseline.notebooks, notebooks, remote.notebooks)
            current = current.copy(baseline = remote)
            if (merged == remote.notebooks) {
                persist(merged, current)
                return
            }
            val request = Submission(remote.serverId, remote.revision, current.clientId, current.sequence + 1, merged)
            current = current.copy(pending = request)
            persist(merged, current)
        }
        fetched = null
        val request = requireNotNull(current.pending)
        val reply = try {
            server.submit(request)
        } catch (_: SyncConflict) {
            val latest = server.read()
            check(connection === current && latest.serverId == request.serverId)
            // With a matching revision, the server rejected the client sequence.
            // A restored backup can share its ID with a more recent installation.
            val retry = if (latest.revision == request.revision) {
                current.copy(clientId = Uuid.random().toString(), sequence = 0, pending = null)
            } else {
                current.copy(pending = null)
            }
            persist(notebooks, retry)
            fetched = latest
            return@repeat
        }
        check(connection === current && reply.serverId == request.serverId)
        val merged = mergeBooks(request.notebooks, notebooks, reply.notebooks)
        persist(merged, current.copy(baseline = reply, sequence = request.sequence, pending = null))
        if (merged == reply.notebooks) return
    }
    throw SyncConflict()
}

internal fun mergeBooks(base: List<Notebook>, local: List<Notebook>, remote: List<Notebook>): List<Notebook> {
    val before = base.associateBy(Notebook::id)
    val mine = local.associateBy(Notebook::id)
    val theirs = remote.associateBy(Notebook::id)
    return (theirs.keys + mine.keys).mapNotNull { id ->
        val original = before[id]
        val here = mine[id]
        val there = theirs[id]
        when {
            here == null -> there.takeIf { original == null }
            original == null && there == null -> here
            there == null -> {
                val surviving = mergeNotes(requireNotNull(original).notes, here.notes, emptyList())
                if (surviving.isEmpty() && here.name == original.name) null
                else Notebook(Uuid.random().toString(), here.name, surviving)
            }
            else -> Notebook(
                id,
                if (here.name != original?.name) here.name else there.name,
                mergeNotes(original?.notes.orEmpty(), here.notes, there.notes),
            )
        }
    }
}

private fun mergeNotes(base: List<Note>, local: List<Note>, remote: List<Note>): List<Note> {
    val before = base.associateBy(Note::id)
    val mine = local.associateBy(Note::id)
    val theirs = remote.associateBy(Note::id)
    return (theirs.keys + mine.keys).mapNotNull { id ->
        val original = before[id]
        val here = mine[id]
        val there = theirs[id]
        when {
            here == null -> there.takeIf { original == null }
            there == null && original == null -> here
            there == null && here == original -> null
            there == null -> here.copy(id = Uuid.random().toString())
            else -> Note(
                id,
                if (here.text != original?.text) here.text else there.text,
                if (here.isDone != original?.isDone) here.isDone else there.isDone,
            )
        }
    }
}
