package android.simnotes

import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFailsWith

class ServerSettingsTest {
    @Test
    fun missingFieldsCannotClearLocalNotes() {
        for (invalid in listOf(
            """{"id":"a","name":"A"}""",
            """{"id":"a","name":"A","notes":[{"id":"m","text":"Milk"}]}""",
            """{"id":"a","name":"A","notes":[]},{"id":"a","name":"B","notes":[]}""",
        )) {
            assertFailsWith<Exception> {
                decodeSnapshot("""{"serverId":"one","revision":1,"notebooks":[$invalid]}""")
            }
        }
    }

    @Test
    fun acceptsBasePathsAndOnlyAllowsLocalHttpWithoutCredentials() {
        assertEquals("https://example.org/notes/sync", syncUrl(" https://example.org/notes/ ", "key"))
        for (host in listOf("127.0.0.1", "10.0.2.2", "172.16.0.5", "192.168.1.1", "[::1]")) {
            val url = "http://$host:8000"
            assertEquals("$url/sync", syncUrl(url, ""))
            assertFailsWith<IllegalArgumentException> { syncUrl(url, "secret") }
        }
        for (url in listOf("", "file:///tmp", "https://u:p@host", "http://example.org",
            "http://172.32.0.1", "http://192.168.0.1.example.org", "https://host?q=x",
            "https://host/#x", "https://host:99999", "http://10.1.1.999")) {
            assertFailsWith<IllegalArgumentException>(url) { syncUrl(url, "") }
        }
    }
}
