import uniqBy from "lodash/uniqBy";
import type { UniqueBy } from "./types/uniqueBy";

export const uniqueBy: UniqueBy = <Item, Key>(items: readonly Item[], reader: (item: Item) => Key): Item[] => {
  return uniqBy(items, reader);
};
