package app.mijote.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.mijote.data.MenuSlot
import app.mijote.data.weekStart
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.util.Locale

private val FreeBg = Color(0xFFF4F8EE)
private val FreeBorder = Color(0xFFB9CF9F)
private val FreeInk = Color(0xFF47632F)
private val Accent = Color(0xFF88442F)

private fun slotTitle(slot: MenuSlot) = slot.title ?: slot.recipe?.title ?: "Aucune recette disponible"

@Composable
private fun CopyThumb(slot: MenuSlot, size: Int, emojiSize: Int) {
    RecipeThumb(
        slot.recipe?.image,
        if (slot.recipe == null && slot.title != null) "📝" else dishEmoji(slot.recipe?.dishType),
        Modifier.size(size.dp).clip(Shapes.Control).clearAndSetSemantics {},
        emojiSize = emojiSize.sp,
    )
}

/**
 * Copy a past meal (FR-ADJ-10): the destination is picked from the scrollable
 * list of coming days (tomorrow through D+20). One tap on a free slot copies
 * immediately; an occupied slot asks for confirmation first.
 */
@Composable
internal fun PlannerPastMealCopy(
    source: MenuSlot,
    today: LocalDate,
    slots: List<MenuSlot>?,
    loading: Boolean,
    busy: Boolean,
    error: String?,
    onPick: (LocalDate, String, MenuSlot?) -> Unit,
    onBack: () -> Unit,
    onRetry: () -> Unit,
) {
    val title = source.title ?: source.recipe?.title
    val sourcePeople = source.people?.let { if (it == 1) "1 pers." else "$it pers." }
    val dates = (1..20).map { today.plusDays(it.toLong()) }
    val bySlot = slots?.associateBy { it.date to it.meal }.orEmpty()
    val weeks = dates.groupBy { it.weekStart() }
    Column(
        Modifier.fillMaxSize().padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        AgendaCard {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                CopyThumb(source, 56, 28)
                Column(Modifier.weight(1f)) {
                    Text(
                        "Copier « ${title ?: "Repas sans recette"} »",
                        fontSize = 16.sp, lineHeight = 20.sp,
                        fontWeight = FontWeight.Bold, color = Sunny.Ink,
                    )
                    val sourceDate = mealMoment(source.date, source.meal)
                        .replaceFirstChar { it.uppercase() }
                    Text(
                        listOfNotNull(sourceDate, sourcePeople).joinToString(" · ") +
                            " — touchez un créneau libre pour copier immédiatement.",
                        fontSize = 12.sp, lineHeight = 16.sp, color = Sunny.InkTitle,
                    )
                }
            }
            if (title.isNullOrBlank()) Text(
                "Ce repas n’a ni recette ni intitulé à copier.",
                Modifier.fillMaxWidth().clip(Shapes.Control).background(Sunny.ErrorBg)
                    .semantics { liveRegion = LiveRegionMode.Polite }.padding(8.dp),
                fontSize = 12.sp, lineHeight = 16.sp, color = Sunny.Ink,
            )
        }
        if (error != null) Text(
            error,
            Modifier.fillMaxWidth().clip(Shapes.Control).background(Sunny.ErrorBg)
                .semantics { liveRegion = LiveRegionMode.Polite }.padding(8.dp),
            fontSize = 12.sp, lineHeight = 16.sp, color = Sunny.Ink,
        )
        when {
            slots == null && loading -> Box(Modifier.fillMaxWidth().weight(1f), Alignment.Center) {
                CircularProgressIndicator(color = Accent)
            }
            slots == null -> Column(
                Modifier.fillMaxWidth().weight(1f),
                verticalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterVertically),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Text("Impossible de charger les prochains jours.", color = Sunny.Ink)
                AgendaAction("Réessayer", onRetry, enabled = !busy)
            }
            else -> LazyColumn(
                Modifier.fillMaxWidth().weight(1f),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                weeks.forEach { (start, weekDates) ->
                    item(key = "week-$start") {
                        Row(
                            Modifier.fillMaxWidth().padding(top = 6.dp),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.Bottom,
                        ) {
                            Text(
                                when (start) {
                                    today.weekStart() -> "CETTE SEMAINE"
                                    today.weekStart().plusWeeks(1) -> "SEMAINE PROCHAINE"
                                    else -> "SEMAINE DU " + DateTimeFormatter
                                        .ofPattern("d MMMM", Locale.FRENCH).format(start).uppercase()
                                },
                                fontSize = 12.sp, fontWeight = FontWeight.Bold, color = Accent,
                            )
                            Text(
                                periodLabel(weekDates.first(), weekDates.last()),
                                fontSize = 12.sp, color = Sunny.InkTitle,
                            )
                        }
                        Row(Modifier.fillMaxWidth().padding(start = 64.dp, top = 2.dp)) {
                            listOf("Midi", "Soir").forEach { label ->
                                Text(
                                    label.uppercase(), Modifier.weight(1f),
                                    fontSize = 11.sp, fontWeight = FontWeight.Bold,
                                    color = Sunny.InkTitle, textAlign = TextAlign.Center,
                                )
                            }
                        }
                    }
                    items(weekDates, key = { it.toEpochDay() }) { date ->
                        Row(
                            Modifier.fillMaxWidth().clip(Shapes.Control).background(Sunny.Card)
                                .border(1.dp, Sunny.Track, Shapes.Control).padding(8.dp),
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Column(Modifier.size(width = 48.dp, height = 56.dp)) {
                                Text(
                                    DateTimeFormatter.ofPattern("EEE", Locale.FRENCH).format(date),
                                    fontSize = 12.sp, color = Sunny.InkTitle,
                                )
                                Text(
                                    date.dayOfMonth.toString(),
                                    fontSize = 18.sp, fontWeight = FontWeight.Bold, color = Sunny.Ink,
                                )
                            }
                            listOf("lunch", "dinner").forEach { meal ->
                                CopySlotCell(
                                    date, meal, bySlot[date to meal],
                                    enabled = !busy && !title.isNullOrBlank(),
                                    modifier = Modifier.weight(1f),
                                ) { target -> onPick(date, meal, target) }
                            }
                        }
                    }
                }
            }
        }
        Row(
            Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            AgendaAction("Annuler", onBack, enabled = !busy)
            Text(
                if (busy) "Copie en cours…"
                else "Créneau occupé : confirmation avant remplacement · jusqu’au " +
                    periodLabel(today.plusDays(20), today.plusDays(20)) + ".",
                Modifier.weight(1f), fontSize = 12.sp, lineHeight = 16.sp, color = Sunny.InkTitle,
            )
        }
    }
}

@Composable
private fun CopySlotCell(
    date: LocalDate,
    meal: String,
    target: MenuSlot?,
    enabled: Boolean,
    modifier: Modifier = Modifier,
    onPick: (MenuSlot?) -> Unit,
) {
    val moment = mealMoment(date, meal)
    if (target == null) {
        Box(
            modifier.heightIn(min = 56.dp).clip(Shapes.Control).background(FreeBg)
                .drawBehind {
                    drawRoundRect(
                        FreeBorder, cornerRadius = CornerRadius(18.dp.toPx()),
                        style = Stroke(1.dp.toPx(), pathEffect = PathEffect.dashPathEffect(floatArrayOf(10f, 8f))),
                    )
                }
                .clickable(enabled = enabled) { onPick(null) }
                .semantics { contentDescription = "$moment : créneau libre. Copier ici" }
                .padding(8.dp),
            contentAlignment = Alignment.Center,
        ) {
            Text("+ Libre", fontSize = 13.sp, fontWeight = FontWeight.SemiBold, color = FreeInk)
        }
    } else {
        Row(
            modifier.heightIn(min = 56.dp).clip(Shapes.Control).background(Sunny.Card)
                .border(1.dp, Sunny.Track, Shapes.Control)
                .clickable(enabled = enabled) { onPick(target) }
                .semantics { contentDescription = "$moment : ${slotTitle(target)}. Remplacer ce repas" }
                .padding(6.dp),
            horizontalArrangement = Arrangement.spacedBy(6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            CopyThumb(target, 34, 17)
            Text(
                slotTitle(target), Modifier.weight(1f),
                fontSize = 12.sp, lineHeight = 15.sp, fontWeight = FontWeight.SemiBold,
                color = Sunny.Ink, maxLines = 3, overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

/** Replacement confirmation: the planned meal and the copy side by side. */
@Composable
internal fun PlannerPastReplacementConfirmation(
    source: MenuSlot,
    target: MenuSlot,
    onDismiss: () -> Unit,
    onConfirm: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("Remplacer le repas prévu ?") },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(
                    "Le ${mealMoment(target.date, target.meal)} est déjà prévu. " +
                        "La copie remplacera le repas actuel.",
                    fontSize = 13.sp, lineHeight = 17.sp, color = Sunny.InkTitle,
                )
                Row(
                    Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    SwapMeal(
                        target,
                        mealMoment(target.date, target.meal).replaceFirstChar { it.uppercase() },
                        Modifier.weight(1f),
                    )
                    Text("→", fontSize = 18.sp, fontWeight = FontWeight.Bold, color = Accent)
                    SwapMeal(
                        source,
                        "Copie" + (source.people?.let { " · $it pers." } ?: ""),
                        Modifier.weight(1f),
                    )
                }
            }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text("Annuler") } },
        confirmButton = {
            TextButton(onClick = onConfirm) { Text("Remplacer ce repas", color = Sunny.Error) }
        },
    )
}

@Composable
private fun SwapMeal(slot: MenuSlot, caption: String, modifier: Modifier = Modifier) {
    Column(
        modifier.clip(Shapes.Control).background(Sunny.Cream)
            .border(1.dp, Sunny.Track, Shapes.Control).padding(10.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        CopyThumb(slot, 64, 32)
        Text(
            slotTitle(slot), fontSize = 13.sp, lineHeight = 16.sp,
            fontWeight = FontWeight.SemiBold, color = Sunny.Ink, textAlign = TextAlign.Center,
        )
        Text(
            caption, fontSize = 11.sp, lineHeight = 14.sp, color = Sunny.InkTitle,
            textAlign = TextAlign.Center,
        )
    }
}
