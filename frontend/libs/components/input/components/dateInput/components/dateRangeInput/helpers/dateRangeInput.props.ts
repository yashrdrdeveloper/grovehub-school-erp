import { INPUT_TYPE } from "../../../../../constants/input.type";
import type { GetDateRangeInputProps } from "./types/dateRangeInput.props";

export const getDateRangeInputProps: GetDateRangeInputProps = (props) => {
  if (props.type === INPUT_TYPE.DATE_RANGE) {
    return props;
  }

  return undefined;
};
