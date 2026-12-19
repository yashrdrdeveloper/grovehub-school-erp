import type React from "react";
import { Dropdown } from "../dropdown";
import { COUNTRY_PICKER_DEFAULT_LABEL } from "./constants/countryPicker.text";
import { getCountryPickerActions } from "./helpers/countryPicker.actions";
import { getCountryPickerLabel } from "./helpers/countryPicker.label";
import { getCountryPickerTrigger } from "./helpers/countryPicker.components";
import type { CountryPickerProps } from "./types/countryPicker.props";

export const CountryPicker: React.FC<CountryPickerProps> = (props) => {
  const { className, disabled = false, label = COUNTRY_PICKER_DEFAULT_LABEL, onValueChange, options, trigger, triggerLabel, value } = props;
  const currentLabel = getCountryPickerLabel({ options, triggerLabel, value });
  const actions = getCountryPickerActions(options, onValueChange);
  const pickerTrigger = getCountryPickerTrigger({ className, currentLabel, disabled, label, trigger });

  return <Dropdown actions={actions} label={__(label)} trigger={pickerTrigger} />;
};
