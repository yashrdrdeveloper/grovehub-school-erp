import type { DropdownAction } from "../../../dropdown/types/dropdown.props";
import type { CountryPickerOption, CountryPickerProps } from "../../types/countryPicker.props";

export type GetCountryPickerActions = (
  options: readonly CountryPickerOption[],
  onValueChange: CountryPickerProps["onValueChange"],
) => DropdownAction[];

export type GetCountryPickerAction = (
  onValueChange: CountryPickerProps["onValueChange"],
  option: CountryPickerOption,
) => DropdownAction;
