package android.simnotes

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import simnotes.shared.generated.resources.Res
import simnotes.shared.generated.resources.ic_list
import simnotes.shared.generated.resources.ic_plus

@Composable
internal fun NotebookGrid(
    notebooks: List<Notebook>,
    openNotebook: (String) -> Unit,
    createNotebook: () -> Unit,
) {
    Column(Modifier.fillMaxSize()) {
        ScreenHeading("Notebooks")
        if (notebooks.isEmpty()) {
            Box(Modifier.weight(1f).fillMaxWidth().padding(24.dp), contentAlignment = Alignment.Center) {
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    val iconShape = RoundedCornerShape(24.dp)
                    Box(
                        Modifier.size(72.dp)
                            .background(MaterialTheme.colorScheme.surfaceContainer, iconShape)
                            .border(1.dp, MaterialTheme.colorScheme.outlineVariant, iconShape),
                        contentAlignment = Alignment.Center,
                    ) {
                        NoteIcon(Res.drawable.ic_list, Modifier.size(36.dp))
                    }
                    Spacer(Modifier.height(16.dp))
                    Text(
                        "No notebooks yet",
                        style = MaterialTheme.typography.headlineSmall,
                        textAlign = TextAlign.Center,
                    )
                    Spacer(Modifier.height(4.dp))
                    Text(
                        "Create one to start taking notes.",
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        textAlign = TextAlign.Center,
                    )
                    Spacer(Modifier.height(20.dp))
                    NewNotebookButton(createNotebook)
                }
            }
        } else {
            LazyVerticalGrid(
                columns = GridCells.Adaptive(136.dp),
                modifier = Modifier.weight(1f),
                contentPadding = PaddingValues(start = 24.dp, top = 8.dp, end = 24.dp, bottom = 12.dp),
                horizontalArrangement = Arrangement.spacedBy(12.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp),
            ) {
                items(notebooks, key = Notebook::id) { notebook ->
                    NotebookCard(notebook) { openNotebook(notebook.id) }
                }
            }
            NewNotebookButton(
                createNotebook,
                Modifier.align(Alignment.End).padding(start = 24.dp, end = 24.dp, bottom = 24.dp),
            )
        }
    }
}

@Composable
private fun NotebookCard(notebook: Notebook, onClick: () -> Unit) {
    val colors = MaterialTheme.colorScheme
    val cover = RoundedCornerShape(topStart = 5.dp, topEnd = 14.dp, bottomEnd = 14.dp, bottomStart = 5.dp)
    Card(
        onClick = onClick,
        modifier = Modifier.fillMaxWidth(),
        shape = cover,
        colors = CardDefaults.cardColors(containerColor = colors.surface),
        border = BorderStroke(1.dp, colors.outlineVariant),
    ) {
        // Leave a narrow strip of white pages visible beneath the cover.
        Box(
            Modifier.fillMaxWidth().padding(bottom = 4.dp)
                .background(colors.surfaceContainer, cover)
                .border(1.dp, colors.outlineVariant, cover),
        ) {
            Row(Modifier.matchParentSize().clip(cover)) {
                Box(Modifier.width(10.dp).fillMaxHeight().background(colors.onSurfaceVariant))
                Spacer(Modifier.width(4.dp))
                Box(Modifier.width(1.dp).fillMaxHeight().background(colors.outlineVariant))
            }
            Column(
                Modifier.fillMaxWidth().heightIn(min = 156.dp)
                    .padding(start = 26.dp, end = 12.dp, top = 18.dp, bottom = 16.dp),
            ) {
                Text(
                    notebook.name,
                    style = MaterialTheme.typography.titleMedium,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                )
                HorizontalDivider(Modifier.padding(vertical = 10.dp))
                notebook.notes.firstOrNull { !it.isDone }?.let { preview ->
                    Text(
                        preview.text,
                        style = MaterialTheme.typography.bodySmall,
                        color = colors.onSurfaceVariant,
                        maxLines = 3,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
        }
    }
}

@Composable
private fun NewNotebookButton(onClick: () -> Unit, modifier: Modifier = Modifier) {
    Button(onClick, modifier.heightIn(min = 56.dp)) {
        NoteIcon(Res.drawable.ic_plus)
        Spacer(Modifier.size(8.dp))
        Text("New notebook")
    }
}
