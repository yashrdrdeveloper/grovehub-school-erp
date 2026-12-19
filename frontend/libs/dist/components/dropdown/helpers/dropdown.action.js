import { BUTTON_VARIANT } from "../../button/constants/button.variant";
import { DROPDOWN_ACTION_TYPE } from "../constants/dropdown.actionType";
import { DROPDOWN_DESTRUCTIVE_ITEM_CLASSES } from "../styles/dropdown.itemClasses";
export const getDropdownActionType = (action) => {
    const { destructive } = action;
    if (destructive === true) {
        return DROPDOWN_ACTION_TYPE.DESTRUCTIVE;
    }
    return DROPDOWN_ACTION_TYPE.DEFAULT;
};
const getDefaultDropdownActionConfig = () => {
    return {
        buttonVariant: BUTTON_VARIANT.GHOST,
        menuItemClassName: undefined,
    };
};
const getDestructiveDropdownActionConfig = () => {
    return {
        buttonVariant: BUTTON_VARIANT.DESTRUCTIVE,
        menuItemClassName: DROPDOWN_DESTRUCTIVE_ITEM_CLASSES,
    };
};
const DROPDOWN_ACTION_TYPE_VS_CONFIG = {
    [DROPDOWN_ACTION_TYPE.DEFAULT]: getDefaultDropdownActionConfig,
    [DROPDOWN_ACTION_TYPE.DESTRUCTIVE]: getDestructiveDropdownActionConfig,
};
export const getDropdownActionConfig = (action) => {
    const actionType = getDropdownActionType(action);
    const getActionConfig = DROPDOWN_ACTION_TYPE_VS_CONFIG[actionType];
    return getActionConfig();
};
