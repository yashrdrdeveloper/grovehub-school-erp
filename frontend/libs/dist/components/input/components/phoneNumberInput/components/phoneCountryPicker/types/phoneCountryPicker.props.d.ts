import type { PhoneCountryOption } from "../../../../../types/input.props";
export interface PhoneCountryPickerProps {
    value: string;
    options: readonly PhoneCountryOption[];
    onValueChange: (countryCode: string) => void;
    disabled?: boolean | undefined;
}
