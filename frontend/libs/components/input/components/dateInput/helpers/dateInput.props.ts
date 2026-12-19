import { INPUT_TYPE } from "../../../constants/input.type";
import type {
  GetDateInputProps,
  GetDateTimeInputProps,
} from "./types/dateInput.props";

export const getDateInputProps: GetDateInputProps = (props) => {
  if (props.type === INPUT_TYPE.DATE) {
    return props;
  }

  return undefined;
};

export const getDateTimeInputProps: GetDateTimeInputProps = (props) => {
  if (props.type === INPUT_TYPE.DATE_TIME) {
    return props;
  }

  return undefined;
};
