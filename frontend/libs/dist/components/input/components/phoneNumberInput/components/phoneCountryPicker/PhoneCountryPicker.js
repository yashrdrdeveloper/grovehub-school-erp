import { jsx as _jsx } from "react/jsx-runtime";
import { CountryPicker } from "../../../../../countryPicker";
import { INPUT_COUNTRY_CODE_LABEL } from "../../../../constants/input.text";
import { mapPhoneCountryOptions } from "./helpers/phoneCountryPicker.options";
export const PhoneCountryPicker = (props) => {
    const { disabled = false, onValueChange, options, value } = props;
    const pickerOptions = mapPhoneCountryOptions(options);
    return _jsx(CountryPicker, { className: "w-16 justify-between px-2 font-mono tabular-nums", disabled: disabled, label: __(INPUT_COUNTRY_CODE_LABEL), onValueChange: onValueChange, options: pickerOptions, value: value });
};
