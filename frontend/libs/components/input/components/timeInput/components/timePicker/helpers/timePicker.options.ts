import _filter from "lodash/filter";
import _map from "lodash/map";
import _padStart from "lodash/padStart";
import _range from "lodash/range";
import _toString from "lodash/toString";
import { INPUT_TIME_DEFAULT_STEP_MINUTES } from "../../../../../constants/input.defaults";
import type { GetTimePickerOptions } from "./types/timePicker.options";

export const getTimePickerOptions: GetTimePickerOptions = (step, min, max) => {
  const stepMinutes = getTimePickerStepMinutes(step);
  const minuteValues = _range(0, 24 * 60, stepMinutes);
  const options = _map(minuteValues, getTimePickerOption);
  const filteredByMin = _filter(
    options,
    (option) => min === undefined || option.value >= min,
  );
  return _filter(
    filteredByMin,
    (option) => max === undefined || option.value <= max,
  );
};

const getTimePickerStepMinutes = (
  step: number | string | undefined,
): number => {
  const stepInSeconds = Number(step);
  if (!Number.isFinite(stepInSeconds) || stepInSeconds <= 0) {
    return INPUT_TIME_DEFAULT_STEP_MINUTES;
  }

  return Math.max(1, Math.floor(stepInSeconds / 60));
};

const getTimePickerOption = (
  minuteOfDay: number,
): { label: string; value: string } => {
  const hour = Math.floor(minuteOfDay / 60);
  const minute = minuteOfDay % 60;
  const hourText = _padStart(_toString(hour), 2, "0");
  const minuteText = _padStart(_toString(minute), 2, "0");
  const value = `${hourText}:${minuteText}`;

  return { label: value, value };
};
