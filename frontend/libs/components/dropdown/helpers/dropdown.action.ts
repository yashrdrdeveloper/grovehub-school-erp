import { BUTTON_VARIANT } from "../../button/constants/button.variant";
import { DROPDOWN_ACTION_TYPE } from "../constants/dropdown.actionType";
import type { DropdownActionType } from "../constants/types/dropdown.actionType";
import { DROPDOWN_DESTRUCTIVE_ITEM_CLASSES } from "../styles/dropdown.itemClasses";
import type {
  GetDropdownActionConfig,
  GetDropdownActionType,
  GetDropdownActionTypeConfig,
} from "./types/dropdown.action";

export const getDropdownActionType: GetDropdownActionType = (action) => {
  const { destructive } = action;
  if (destructive === true) {
    return DROPDOWN_ACTION_TYPE.DESTRUCTIVE;
  }

  return DROPDOWN_ACTION_TYPE.DEFAULT;
};

const getDefaultDropdownActionConfig: GetDropdownActionTypeConfig = () => {
  return {
    buttonVariant: BUTTON_VARIANT.GHOST,
    menuItemClassName: undefined,
  };
};

const getDestructiveDropdownActionConfig: GetDropdownActionTypeConfig = () => {
  return {
    buttonVariant: BUTTON_VARIANT.DESTRUCTIVE,
    menuItemClassName: DROPDOWN_DESTRUCTIVE_ITEM_CLASSES,
  };
};

const DROPDOWN_ACTION_TYPE_VS_CONFIG: Record<
  DropdownActionType,
  GetDropdownActionTypeConfig
> = {
  [DROPDOWN_ACTION_TYPE.DEFAULT]: getDefaultDropdownActionConfig,
  [DROPDOWN_ACTION_TYPE.DESTRUCTIVE]: getDestructiveDropdownActionConfig,
};

export const getDropdownActionConfig: GetDropdownActionConfig = (action) => {
  const actionType = getDropdownActionType(action);
  const getActionConfig = DROPDOWN_ACTION_TYPE_VS_CONFIG[actionType];
  return getActionConfig();
};
