import type { DROPDOWN_PRESENTATION } from "../dropdown.presentation";

export type DropdownPresentation = (typeof DROPDOWN_PRESENTATION)[keyof typeof DROPDOWN_PRESENTATION];
