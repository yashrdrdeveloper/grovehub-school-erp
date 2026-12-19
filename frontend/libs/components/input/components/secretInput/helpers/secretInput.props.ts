import { INPUT_TYPE } from "../../../constants/input.type";
import type { GetSecretInputProps } from "./types/secretInput.props";

export const getSecretInputProps: GetSecretInputProps = (props) => {
  if (props.type === INPUT_TYPE.SECRET) {
    return props;
  }

  return undefined;
};
