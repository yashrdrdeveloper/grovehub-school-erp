import type { SortBy } from "./types/sortBy";

export const sortBy: SortBy = <Item>(items: readonly Item[], compare: (left: Item, right: Item) => number): Item[] => {
  return [...items].sort(compare);
};
