export type GroupBy = <Item, Key>(items: readonly Item[], reader: (item: Item) => Key) => Map<Key, Item[]>;
