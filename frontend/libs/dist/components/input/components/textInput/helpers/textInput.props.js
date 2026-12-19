import { INPUT_TYPE } from "../../../constants/input.type";
export const getTextInputProps = (props) => {
    const { type } = props;
    if (type === INPUT_TYPE.SECRET ||
        type === INPUT_TYPE.NUMBER ||
        type === INPUT_TYPE.CURRENCY ||
        type === INPUT_TYPE.TIME ||
        type === INPUT_TYPE.DATE ||
        type === INPUT_TYPE.DATE_RANGE ||
        type === INPUT_TYPE.DATE_TIME ||
        type === INPUT_TYPE.PHONE_NUMBER) {
        return undefined;
    }
    return props;
};
