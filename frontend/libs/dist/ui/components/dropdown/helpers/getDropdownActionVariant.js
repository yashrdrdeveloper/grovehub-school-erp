import { BUTTON_VARIANT } from "../../button/constants/button.variant";
export const getDropdownActionVariant = (action) => {
    if (action.destructive)
        return BUTTON_VARIANT.DESTRUCTIVE;
    return BUTTON_VARIANT.GHOST;
};
