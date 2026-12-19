import { INPUT_TYPE } from "../../../constants/input.type";
export const getDateInputProps = (props) => {
    if (props.type === INPUT_TYPE.DATE) {
        return props;
    }
    return undefined;
};
export const getDateTimeInputProps = (props) => {
    if (props.type === INPUT_TYPE.DATE_TIME) {
        return props;
    }
    return undefined;
};
