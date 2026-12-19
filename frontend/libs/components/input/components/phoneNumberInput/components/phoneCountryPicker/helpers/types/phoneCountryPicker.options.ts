import type { CountryPickerOption } from "../../../../../../../countryPicker";
import type { PhoneCountryOption } from "../../../../../../types/input.props";

export type MapPhoneCountryOptions = (
  options: readonly PhoneCountryOption[],
) => readonly CountryPickerOption[];
