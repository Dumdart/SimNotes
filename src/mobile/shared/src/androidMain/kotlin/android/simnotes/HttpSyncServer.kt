package android.simnotes

import java.io.IOException
import java.net.HttpURLConnection
import java.net.Proxy
import java.net.URL
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject

internal class ServerError(val reason: String) : IOException(reason)

internal class HttpSyncServer(base: String, private val key: String) : SyncServer {
    private val endpoint = URL(syncUrl(base, key))
    private val json = Json { encodeDefaults = true }

    override suspend fun read() = exchange(null)
    override suspend fun submit(request: Submission) = exchange(request)

    private suspend fun exchange(request: Submission?): Snapshot = withContext(Dispatchers.IO) {
        val connection = if (endpoint.protocol == "http") endpoint.openConnection(Proxy.NO_PROXY)
            else endpoint.openConnection()
        val http = connection as HttpURLConnection
        try {
            http.instanceFollowRedirects = false
            http.useCaches = false
            http.connectTimeout = 8000
            http.readTimeout = 15000
            http.setRequestProperty("Accept", "application/json")
            if (key.isNotEmpty()) http.setRequestProperty("Authorization", key)
            if (request != null) {
                val body = json.encodeToString(request).encodeToByteArray()
                http.requestMethod = "POST"
                http.doOutput = true
                http.setFixedLengthStreamingMode(body.size)
                http.setRequestProperty("Content-Type", "application/json")
                http.outputStream.use { it.write(body) }
            }
            when (http.responseCode) {
                200 -> http.inputStream.bufferedReader(Charsets.UTF_8).use { decodeSnapshot(it.readText()) }
                401, 403 -> throw ServerError("Check your API key.")
                409 -> throw SyncConflict()
                else -> throw ServerError("Check the server URL and SimNotes version.")
            }
        } finally {
            http.disconnect()
        }
    }
}

// The local file accepts omitted defaults. A partial response must never be
// interpreted as a server deletion or a restore from Done.
internal fun decodeSnapshot(body: String): Snapshot {
    val root = Json.parseToJsonElement(body)
    for (book in root.jsonObject.getValue("notebooks").jsonArray) {
        for (note in book.jsonObject.getValue("notes").jsonArray) {
            require("isDone" in note.jsonObject)
        }
    }
    val snapshot = Json.decodeFromJsonElement(Snapshot.serializer(), root)
    require(snapshot.serverId.isNotBlank() && snapshot.revision > 0)
    val ids = mutableSetOf<String>()
    for (book in snapshot.notebooks) {
        require(book.id.isNotBlank() && ids.add(book.id) && book.name.isNotBlank())
        for (note in book.notes) {
            require(note.id.isNotBlank() && ids.add(note.id) && note.text.isNotBlank())
        }
    }
    return snapshot
}
