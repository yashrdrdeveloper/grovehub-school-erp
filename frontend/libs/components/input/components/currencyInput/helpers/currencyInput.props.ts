import { INPUT_TYPE } from "../../../constants/input.type";
import type { GetCurrencyInputProps } from "./types/currencyInput.props";

export const getCurrencyInputProps: GetCurrencyInputProps = (props) => {
  if (props.type === INPUT_TYPE.CURRENCY) return props;
  return undefined;
};
