import { DROPDOWN_DESTRUCTIVE_ITEM_CLASSES } from "../styles/dropdown.itemClasses";
export const getDropdownActionClassName = (action) => {
    if (action.destructive)
        return DROPDOWN_DESTRUCTIVE_ITEM_CLASSES;
    return undefined;
};
