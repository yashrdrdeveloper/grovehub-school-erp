import type { DropdownAction } from "../../../dropdown";
import type { PhoneCountryOption } from "../../types/input.props";

export type GetPhoneNumberCountryActions = (
  options: readonly PhoneCountryOption[],
  onSelectCountryCode: (countryCode: string) => void,
) => readonly DropdownAction[];
