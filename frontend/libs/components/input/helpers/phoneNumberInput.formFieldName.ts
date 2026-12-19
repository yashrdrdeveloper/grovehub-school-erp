import _isUndefined from "lodash/isUndefined";
import { INPUT_PHONE_NUMBER_VALUE_SEPARATOR } from "../constants/input.phoneNumber";
import type { GetPhoneNumberInputFieldName } from "./types/phoneNumberInput.formFieldName";

export const getPhoneNumberInputFieldName: GetPhoneNumberInputFieldName = (
  name,
  field,
) => {
  if (_isUndefined(name)) {
    return undefined;
  }

  return `${name}${INPUT_PHONE_NUMBER_VALUE_SEPARATOR}${field}`;
};
