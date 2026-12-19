import { INPUT_TYPE } from "../../../constants/input.type";
import type { GetPhoneNumberInputProps } from "./types/phoneNumberInput.props";

export const getPhoneNumberInputProps: GetPhoneNumberInputProps = (props) => {
  if (props.type === INPUT_TYPE.PHONE_NUMBER) {
    return props;
  }

  return undefined;
};
