import { INPUT_TYPE } from "../../../constants/input.type";
export const getSecretInputProps = (props) => {
    if (props.type === INPUT_TYPE.SECRET) {
        return props;
    }
    return undefined;
};
