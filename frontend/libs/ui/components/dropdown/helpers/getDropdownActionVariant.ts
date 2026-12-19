import { BUTTON_VARIANT } from "../../button/constants/button.variant";
import type { ButtonVariant } from "../../button/constants/types/button.variant";
import type { DropdownAction } from "../types/dropdown.props";

export const getDropdownActionVariant = (action: DropdownAction): ButtonVariant => {
  if (action.destructive) return BUTTON_VARIANT.DESTRUCTIVE;
  return BUTTON_VARIANT.GHOST;
};
