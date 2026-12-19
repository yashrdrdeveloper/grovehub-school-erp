import type { INPUT_DATE_PICKER_MODE } from "../input.datePickerMode";

export type InputDatePickerMode = (typeof INPUT_DATE_PICKER_MODE)[keyof typeof INPUT_DATE_PICKER_MODE];
