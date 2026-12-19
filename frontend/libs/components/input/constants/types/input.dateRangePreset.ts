import type { INPUT_DATE_RANGE_PRESET } from "../input.dateRangePreset";

export type InputDateRangePreset = (typeof INPUT_DATE_RANGE_PRESET)[keyof typeof INPUT_DATE_RANGE_PRESET];
