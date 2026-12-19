import _isUndefined from "lodash/isUndefined";
import { INPUT_PHONE_NUMBER_VALUE_SEPARATOR } from "../constants/input.phoneNumber";
export const getPhoneNumberInputFieldName = (name, field) => {
    if (_isUndefined(name)) {
        return undefined;
    }
    return `${name}${INPUT_PHONE_NUMBER_VALUE_SEPARATOR}${field}`;
};
