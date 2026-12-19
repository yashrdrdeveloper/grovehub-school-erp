import { INPUT_TYPE } from "../../../constants/input.type";
export const getCurrencyInputProps = (props) => {
    if (props.type === INPUT_TYPE.CURRENCY)
        return props;
    return undefined;
};
