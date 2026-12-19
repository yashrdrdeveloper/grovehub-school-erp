import _map from "lodash/map";
import type { CountryPickerOption } from "../../../../../../countryPicker";
import type { PhoneCountryOption } from "../../../../../types/input.props";
import type { MapPhoneCountryOptions } from "./types/phoneCountryPicker.options";

const mapPhoneCountryOption = (
  option: PhoneCountryOption,
): CountryPickerOption => {
  return { label: option.label, value: option.countryCode };
};

export const mapPhoneCountryOptions: MapPhoneCountryOptions = (options) => {
  return _map(options, mapPhoneCountryOption);
};
