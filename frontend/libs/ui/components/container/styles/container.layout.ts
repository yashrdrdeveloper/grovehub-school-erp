import type { LayoutAlign, LayoutJustify, SpacingSize } from "../../types/layout.props";

export const CONTAINER_FLEX_DIRECTION_CLASSES: Record<"row" | "column", string> = {
  row: "flex-row",
  column: "flex-col",
};

export const CONTAINER_FLEX_ALIGN_CLASSES: Record<LayoutAlign, string> = {
  start: "items-start",
  center: "items-center",
  end: "items-end",
  stretch: "items-stretch",
};

export const CONTAINER_FLEX_JUSTIFY_CLASSES: Record<LayoutJustify, string> = {
  start: "justify-start",
  center: "justify-center",
  end: "justify-end",
  between: "justify-between",
};

export const CONTAINER_GAP_CLASSES: Record<SpacingSize, string> = {
  none: "gap-0",
  xs: "gap-1",
  sm: "gap-2",
  md: "gap-3",
  lg: "gap-4",
  xl: "gap-6",
};

export const CONTAINER_GRID_COLUMN_CLASSES: Record<1 | 2 | 3 | 4, string> = {
  1: "grid-cols-1",
  2: "grid-cols-1 sm:grid-cols-2",
  3: "grid-cols-1 sm:grid-cols-2 lg:grid-cols-3",
  4: "grid-cols-1 sm:grid-cols-2 lg:grid-cols-4",
};

export const CONTAINER_STACK_CLASSES = "flex flex-col";

export const CONTAINER_FLEX_BASE_CLASSES = "flex";

export const CONTAINER_GRID_BASE_CLASSES = "grid";

export const CONTAINER_SECTION_CLASSES = "space-y-4";

export const CONTAINER_FLEX_WRAP_CLASSES = "flex-wrap";
