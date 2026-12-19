import { INPUT_TYPE } from "../../../constants/input.type";
import type { GetTimeInputProps } from "./types/timeInput.props";

export const getTimeInputProps: GetTimeInputProps = (props) => {
  if (props.type === INPUT_TYPE.TIME) {
    return props;
  }

  return undefined;
};
