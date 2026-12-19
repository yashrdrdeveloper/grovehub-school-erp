import type React from "react";
import { CountryPicker } from "../../../../../countryPicker";
import { INPUT_COUNTRY_CODE_LABEL } from "../../../../constants/input.text";
import { mapPhoneCountryOptions } from "./helpers/phoneCountryPicker.options";
import type { PhoneCountryPickerProps } from "./types/phoneCountryPicker.props";

export const PhoneCountryPicker: React.FC<PhoneCountryPickerProps> = (props) => {
  const { disabled = false, onValueChange, options, value } = props;
  const pickerOptions = mapPhoneCountryOptions(options);

  return <CountryPicker className="w-16 justify-between px-2 font-mono tabular-nums" disabled={disabled} label={__(INPUT_COUNTRY_CODE_LABEL)} onValueChange={onValueChange} options={pickerOptions} value={value} />;
};
