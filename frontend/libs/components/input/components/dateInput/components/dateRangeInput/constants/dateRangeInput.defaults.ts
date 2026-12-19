import type { DateRangeValue } from "../../../../../types/input.props";
import { INPUT_DATE_RANGE_PRESET } from "../../../../../constants/input.dateRangePreset";

export const DATE_RANGE_INPUT_DEFAULT_VALUE: DateRangeValue = {
  startDate: null,
  endDate: null,
  presetId: INPUT_DATE_RANGE_PRESET.CUSTOM,
};
