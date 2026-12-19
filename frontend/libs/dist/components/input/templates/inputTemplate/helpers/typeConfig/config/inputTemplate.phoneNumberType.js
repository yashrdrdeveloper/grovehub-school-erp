import { PhoneNumberInput } from "../../../../../components/phoneNumberInput";
import { INPUT_TYPE } from "../../../../../constants/input.type";
export const getPhoneNumberInputTypeConfig = () => {
    return {
        [INPUT_TYPE.PHONE_NUMBER]: { renderer: PhoneNumberInput },
    };
};
