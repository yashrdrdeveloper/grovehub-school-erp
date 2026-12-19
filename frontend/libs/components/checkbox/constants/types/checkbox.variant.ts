import type { CHECKBOX_VARIANT } from "../checkbox.variant";

export type CheckboxVariant = (typeof CHECKBOX_VARIANT)[keyof typeof CHECKBOX_VARIANT];
