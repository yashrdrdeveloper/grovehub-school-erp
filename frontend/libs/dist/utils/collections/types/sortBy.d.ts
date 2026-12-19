export type SortBy = <Item>(items: readonly Item[], compare: (left: Item, right: Item) => number) => Item[];
