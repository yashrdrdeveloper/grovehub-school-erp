export type UniqueBy = <Item, Key>(items: readonly Item[], reader: (item: Item) => Key) => Item[];
