import _isUndefined from "lodash/isUndefined";
import type React from "react";
import { InputBase } from "../../../inputBase";
import { INPUT_DATE_RANGE_END_FIELD, INPUT_DATE_RANGE_PRESET_FIELD, INPUT_DATE_RANGE_START_FIELD } from "../../../../constants/input.dateRange";
import { INPUT_DATE_PICKER_MODE } from "../../../../constants/input.datePickerMode";
import { getDateInputTimestamp } from "../../../../helpers/dateInput.calendar";
import type { DatePickerFormValuesProps } from "./types/datePickerFormValues.props";

export const DatePickerFormValues: React.FC<DatePickerFormValuesProps> = (props) => {
  const { disabled, mode, name, value } = props;

  if (_isUndefined(name)) {
    return null;
  }

  if (mode === INPUT_DATE_PICKER_MODE.SINGLE) {
    return <InputBase disabled={disabled} name={name} type="hidden" value={value.startDate === null ? "" : getDateInputTimestamp(value.startDate)} />;
  }

  return (
    <>
      <InputBase disabled={disabled} name={`${name}.${INPUT_DATE_RANGE_START_FIELD}`} type="hidden" value={value.startDate === null ? "" : getDateInputTimestamp(value.startDate)} />
      <InputBase disabled={disabled} name={`${name}.${INPUT_DATE_RANGE_END_FIELD}`} type="hidden" value={value.endDate === null ? "" : getDateInputTimestamp(value.endDate)} />
      <InputBase disabled={disabled} name={`${name}.${INPUT_DATE_RANGE_PRESET_FIELD}`} type="hidden" value={value.presetId} />
    </>
  );
};
