import { INPUT_TYPE } from "../../../constants/input.type";
export const getPhoneNumberInputProps = (props) => {
    if (props.type === INPUT_TYPE.PHONE_NUMBER) {
        return props;
    }
    return undefined;
};
