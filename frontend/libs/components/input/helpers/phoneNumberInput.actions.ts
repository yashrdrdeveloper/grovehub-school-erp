import _map from "lodash/map";
import _partial from "lodash/partial";
import type { DropdownAction } from "../../dropdown";
import type { PhoneCountryOption } from "../types/input.props";
import type { GetPhoneNumberCountryActions } from "./types/phoneNumberInput.actions";

const createPhoneCountryAction = (
  onSelectCountryCode: (countryCode: string) => void,
  option: PhoneCountryOption,
): DropdownAction => {
  return {
    id: option.countryCode,
    label: option.label,
    onSelect: _partial(onSelectCountryCode, option.countryCode),
  };
};

export const getPhoneNumberCountryActions: GetPhoneNumberCountryActions = (
  options,
  onSelectCountryCode,
) => {
  const createAction = _partial(createPhoneCountryAction, onSelectCountryCode);
  return _map(options, createAction);
};
