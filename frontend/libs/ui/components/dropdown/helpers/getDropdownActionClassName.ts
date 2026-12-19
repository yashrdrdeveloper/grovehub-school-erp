import { DROPDOWN_DESTRUCTIVE_ITEM_CLASSES } from "../styles/dropdown.itemClasses";
import type { DropdownAction } from "../types/dropdown.props";

export const getDropdownActionClassName = (action: DropdownAction): string | undefined => {
  if (action.destructive) return DROPDOWN_DESTRUCTIVE_ITEM_CLASSES;
  return undefined;
};
