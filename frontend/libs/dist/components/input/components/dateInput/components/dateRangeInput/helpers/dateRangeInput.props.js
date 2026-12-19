import { INPUT_TYPE } from "../../../../../constants/input.type";
export const getDateRangeInputProps = (props) => {
    if (props.type === INPUT_TYPE.DATE_RANGE) {
        return props;
    }
    return undefined;
};
