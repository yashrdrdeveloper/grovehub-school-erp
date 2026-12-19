import _map from "lodash/map";
import _partial from "lodash/partial";
import type { DropdownAction } from "../../dropdown/types/dropdown.props";
import type { GetCountryPickerActions, GetCountryPickerAction } from "./types/countryPicker.actions";

export const getCountryPickerActions: GetCountryPickerActions = (options, onValueChange) => {
  const createAction = _partial(getCountryPickerAction, onValueChange);

  return _map(options, createAction);
};

const getCountryPickerAction: GetCountryPickerAction = (onValueChange, option) => {
  const onSelect = (): void => onValueChange(option.value);
  const action: DropdownAction = { id: option.value, label: option.label, onSelect };

  return action;
};
