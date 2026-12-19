import type { ButtonVariant } from "../../../button/constants/types/button.variant";
import type { DropdownActionType } from "../../constants/types/dropdown.actionType";
import type { DropdownAction } from "../../types/dropdown.props";

export interface DropdownActionConfig {
  buttonVariant: ButtonVariant;
  menuItemClassName: string | undefined;
}

export type GetDropdownActionConfig = (action: DropdownAction) => DropdownActionConfig;

export type GetDropdownActionType = (action: DropdownAction) => DropdownActionType;

export type GetDropdownActionTypeConfig = () => DropdownActionConfig;
