import { INPUT_TYPE } from "../../../constants/input.type";
export const getNumberInputProps = (props) => {
    if (props.type === INPUT_TYPE.NUMBER)
        return props;
    return undefined;
};
