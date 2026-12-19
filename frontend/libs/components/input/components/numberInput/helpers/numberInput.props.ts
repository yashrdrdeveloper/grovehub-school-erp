import { INPUT_TYPE } from "../../../constants/input.type";
import type { GetNumberInputProps } from "./types/numberInput.props";

export const getNumberInputProps: GetNumberInputProps = (props) => {
  if (props.type === INPUT_TYPE.NUMBER) return props;
  return undefined;
};
