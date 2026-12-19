import type { CountryPickerOption } from "../../types/countryPicker.props";
export interface GetCountryPickerLabelInput {
    options: readonly CountryPickerOption[];
    triggerLabel?: string | undefined;
    value: string;
}
export type GetCountryPickerLabel = (input: GetCountryPickerLabelInput) => string;
