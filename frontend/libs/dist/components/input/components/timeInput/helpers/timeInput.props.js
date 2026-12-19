import { INPUT_TYPE } from "../../../constants/input.type";
export const getTimeInputProps = (props) => {
    if (props.type === INPUT_TYPE.TIME) {
        return props;
    }
    return undefined;
};
