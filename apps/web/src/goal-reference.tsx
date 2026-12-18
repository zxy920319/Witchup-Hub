import type { Card } from "./board-client";
import { t } from "./pwa-language";

export function goalAncestors(cards: Card[], parent: string | null) {
  const sources: Card[] = [];
  const byID = new Map(cards.map(c => [c.ID, c]));
  const seen = new Set<string>();
  while (parent && !seen.has(parent)) {
    seen.add(parent);
    const card = byID.get(parent);
    if (!card) break;
    if (card.Goal && !card.Archived) sources.push(card);
    parent = card.Parent;
  }
  return sources;
}

export function GoalReference({card, cards}: {card: Card; cards: Card[]}) {
  if (!card.GoalSource) return null;
  const source = goalAncestors(cards, card.Parent).find(c => c.ID === card.GoalSource);
  return <section className="task-description">
    <h2>{t("Referenced goal", "引用目标")} · {source?.Key ?? card.GoalSourceKey}
      {source && " v" + source.GoalVersion}</h2>
    <p>{source?.Goal ?? t("No longer applicable. Review the source.", "引用已失效，请重新核对目标来源。")}</p>
  </section>;
}
