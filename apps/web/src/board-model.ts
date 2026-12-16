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

export function childIndex<T extends {Parent:string|null}>(cards:T[]) {
  const children = new Map<string,T[]>();
  for (const card of cards) {
    const parent=card.Parent;
    if (!parent) continue;
    const siblings=children.get(parent) ?? [];
    siblings.push(card);
    children.set(parent,siblings);
  }
  return children;
}

export function groupSnapshot<T extends { ID: string; Parent: string | null; Version: number; State: string }>(
  cards: T[], root: string,
) {
  const children = childIndex(cards);
  const versions: Record<string, number> = {};
  const queue = [root];
  let pending = 0;
  for (const id of queue) {
    for (const child of children.get(id) ?? []) {
      if (child.ID === root || Object.hasOwn(versions, child.ID)) continue;
      versions[child.ID] = child.Version;
      queue.push(child.ID);
      if (!["done", "cancelled"].includes(child.State)) pending++;
    }
  }
  return { versions, pending };
}
