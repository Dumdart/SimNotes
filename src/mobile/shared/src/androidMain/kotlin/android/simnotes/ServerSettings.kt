package android.simnotes

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.navigationevent.NavigationEventInfo
import androidx.navigationevent.compose.NavigationBackHandler
import androidx.navigationevent.compose.rememberNavigationEventState
import java.net.Inet6Address
import java.net.InetAddress
import java.net.URI
import org.jetbrains.compose.resources.painterResource
import simnotes.shared.generated.resources.Res
import simnotes.shared.generated.resources.ic_warning

internal fun syncUrl(input: String, key: String): String {
    val base = input.trim().trimEnd('/')
    val uri = URI.create(base)
    val host = requireNotNull(uri.host)
    require(uri.rawUserInfo == null && uri.rawQuery == null && uri.rawFragment == null)
    require(uri.port == -1 || uri.port in 1..65535)
    require(key.all { it.code in 32..126 })
    require(uri.scheme == "https" || (uri.scheme == "http" && key.isEmpty() && localIp(host)))
    return "$base/sync"
}

private fun localIp(host: String): Boolean {
    if (host.startsWith("[") && '%' !in host) {
        val ip = runCatching { InetAddress.getByName(host.removeSurrounding("[", "]")) }.getOrNull()
        return ip is Inet6Address && (ip.isLoopbackAddress || (ip.address[0].toInt() and 254) == 252)
    }
    val parts = host.split('.').map { part ->
        val value = part.toIntOrNull() ?: return false
        if (value !in 0..255 || value.toString() != part) return false
        value
    }
    return parts.size == 4 && (parts[0] == 10 || parts[0] == 127 ||
        (parts[0] == 172 && parts[1] in 16..31) || (parts[0] == 192 && parts[1] == 168))
}

@Composable
internal fun ServerSettings(
    savedUrl: String,
    savedKey: String,
    connected: Boolean,
    busy: Boolean,
    problem: String?,
    status: SyncStatus?,
    onConnect: (String, String) -> Unit,
    onDisable: () -> Unit,
    onBack: () -> Unit,
) {
    var enabled by remember(connected) { mutableStateOf(connected) }
    var url by remember(savedUrl) { mutableStateOf(savedUrl) }
    var key by remember(savedKey) { mutableStateOf(savedKey) }
    var error by remember { mutableStateOf<String?>(null) }
    var confirm by remember { mutableStateOf(false) }
    val context = LocalContext.current
    val cleartext = url.trim().startsWith("http://")
    var awaitingConnect by remember { mutableStateOf(false) }
    var localAccess by remember {
        mutableStateOf(Build.VERSION.SDK_INT < 37 ||
            context.checkSelfPermission(Manifest.permission.ACCESS_LOCAL_NETWORK) == PackageManager.PERMISSION_GRANTED)
    }
    val permission = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        localAccess = granted
        if (granted && awaitingConnect) onConnect(url.trim().trimEnd('/'), key)
        if (!granted) error = "Allow local network access to connect to your server."
        awaitingConnect = false
    }
    fun connect() {
        val base = url.trim().trimEnd('/')
        val host = URI.create(base).host
        if (!localAccess && (cleartext || localIp(host) || host.endsWith(".local"))) {
            awaitingConnect = true
            permission.launch(Manifest.permission.ACCESS_LOCAL_NETWORK)
        } else onConnect(base, key)
    }
    NavigationBackHandler(
        state = rememberNavigationEventState(NavigationEventInfo.None),
        isBackEnabled = true,
        onBackCompleted = { if (!busy) onBack() },
    )
    Column(Modifier.fillMaxSize().safeDrawingPadding().imePadding()) {
        AppBar(backLabel = "Notebooks", onBack = { if (!busy) onBack() })
        Column(
            Modifier.verticalScroll(rememberScrollState()).padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            Text("Server settings", style = MaterialTheme.typography.headlineLarge)
            Row(
                Modifier.fillMaxWidth().toggleable(enabled, enabled = !busy, role = Role.Switch) {
                    if (!it && connected) onDisable() else enabled = it
                },
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text("Enable sync", Modifier.weight(1f), style = MaterialTheme.typography.titleMedium)
                Switch(checked = enabled, onCheckedChange = null)
            }
            if (enabled) {
                Text("Sync notebooks with your own server. Offline edits upload when you reconnect.")
                val warning = Color(0xFFC45800)
                OutlinedTextField(
                    value = url,
                    onValueChange = {
                        if (it != url) key = ""
                        url = it
                        error = null
                    },
                    modifier = Modifier.fillMaxWidth(),
                    label = { Text("Server URL") },
                    colors = if (cleartext) OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = warning,
                        unfocusedBorderColor = warning,
                        disabledBorderColor = warning,
                    ) else OutlinedTextFieldDefaults.colors(),
                    trailingIcon = if (cleartext) {
                        {
                            IconButton(onClick = {
                                Toast.makeText(
                                    context,
                                    "HTTP sends notes unencrypted. Use a trusted network. Keys need HTTPS.",
                                    Toast.LENGTH_LONG,
                                ).show()
                            }) {
                                Icon(
                                    painterResource(Res.drawable.ic_warning),
                                    contentDescription = "HTTP security warning",
                                    tint = warning,
                                )
                            }
                        }
                    } else null,
                    placeholder = { Text("https://notes.example.com") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                    enabled = !busy,
                    singleLine = true,
                )
                if (!cleartext) {
                    OutlinedTextField(
                        value = key,
                        onValueChange = {
                            key = it
                            error = null
                        },
                        modifier = Modifier.fillMaxWidth(),
                        label = { Text("API key (optional)") },
                        visualTransformation = PasswordVisualTransformation(),
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
                        enabled = !busy,
                        singleLine = true,
                    )
                }
                if (!localAccess && !cleartext && problem != null) {
                    TextButton(onClick = { permission.launch(Manifest.permission.ACCESS_LOCAL_NETWORK) }) {
                        Text("Allow local network access")
                    }
                }
                (error ?: problem)?.let { Text(it) }
                Button(
                    modifier = Modifier.align(Alignment.End),
                    enabled = !busy,
                    onClick = {
                        error = null
                        if (runCatching { syncUrl(url, key) }.isFailure) {
                            error = "Enter a valid server URL."
                        } else if (savedUrl != url.trim().trimEnd('/')) confirm = true
                        else connect()
                    },
                ) { Text(if (busy) "Connecting…" else "Connect") }
                SyncLegend(status.takeIf { url == savedUrl && key == savedKey })
            } else {
                Text("Your notebooks are saved on this device. Enable sync to connect to a self-hosted server.")
            }
        }
    }
    if (confirm) {
        val first = savedUrl.isEmpty()
        AlertDialog(
            onDismissRequest = { confirm = false },
            title = { Text(if (first) "Sync your notebooks?" else "Switch servers?") },
            text = {
                Text(if (first) "Upload all notebooks, including Done notes, to $url and download its notebooks."
                    else "Save pending edits to your current server, then replace the notebooks on this device with those from $url.")
            },
            confirmButton = {
                TextButton(onClick = {
                    confirm = false
                    connect()
                }) { Text(if (first) "Start sync" else "Switch servers") }
            },
            dismissButton = { TextButton(onClick = { confirm = false }) { Text("Cancel") } },
        )
    }
}

@Composable
private fun SyncLegend(status: SyncStatus?) {
    HorizontalDivider()
    Text("Sync status", style = MaterialTheme.typography.titleMedium)
    Text(
        "Tap the cloud on the Notebooks screen to sync now.",
        style = MaterialTheme.typography.bodyMedium,
    )
    for (state in SyncStatus.entries) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            SyncIcon(state)
            Column {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(state.label, style = MaterialTheme.typography.labelLarge)
                    if (state == status) {
                        Text("(current)", Modifier.padding(start = 6.dp), style = MaterialTheme.typography.labelSmall)
                    }
                }
                Text(
                    state.explanation,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}
