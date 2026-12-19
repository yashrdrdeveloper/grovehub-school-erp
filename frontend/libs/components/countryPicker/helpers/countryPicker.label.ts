import _defaultTo from "lodash/defaultTo";
import _find from "lodash/find";
import _get from "lodash/get";
import type { GetCountryPickerLabel } from "./types/countryPicker.label";

export const getCountryPickerLabel: GetCountryPickerLabel = (input) => {
  const { options, triggerLabel, value } = input;
  const selectedOption = _find(options, { value });
  const selectedValue = _get(selectedOption, "value", value);

  return _defaultTo(triggerLabel, selectedValue);
};
