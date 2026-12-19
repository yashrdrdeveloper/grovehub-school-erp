import type { DROPDOWN_ACTION_TYPE } from "../dropdown.actionType";

export type DropdownActionType = (typeof DROPDOWN_ACTION_TYPE)[keyof typeof DROPDOWN_ACTION_TYPE];
