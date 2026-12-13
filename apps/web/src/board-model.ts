export const stages = ["todo", "in_progress", "done"] as const;
export function unfinishedParents<T, P>(
  cards: T[],
  state: (card: T) => string,
  parent: (card: T) => P,
) {
  return new Set(
    cards
      .filter((card) => !["done", "cancelled"].includes(state(card)))
      .map(parent),
  );
}
