import type { TimePickerOption } from "../../types/timePickerOption";

export type GetTimePickerOptions = (
  step: number | string | undefined,
  min: string | number | undefined,
  max: string | number | undefined,
) => readonly TimePickerOption[];
