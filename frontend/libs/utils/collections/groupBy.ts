import type { GroupBy } from "./types/groupBy";

export const groupBy: GroupBy = <Item, Key>(items: readonly Item[], reader: (item: Item) => Key): Map<Key, Item[]> => {
  const groups = new Map<Key, Item[]>();
  for (const item of items) {
    const key = reader(item);
    const group = groups.get(key);
    if (group) group.push(item);
    else groups.set(key, [item]);
  }
  return groups;
};
