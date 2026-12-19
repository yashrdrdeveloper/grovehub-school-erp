import type { INPUT_TYPE } from "../input.type";

export type InputType = (typeof INPUT_TYPE)[keyof typeof INPUT_TYPE];

export type StandardInputType = Exclude<
  InputType,
  | typeof INPUT_TYPE.NUMBER
  | typeof INPUT_TYPE.CURRENCY
  | typeof INPUT_TYPE.PHONE_NUMBER
  | typeof INPUT_TYPE.DATE
  | typeof INPUT_TYPE.DATE_RANGE
  | typeof INPUT_TYPE.DATE_TIME
  | typeof INPUT_TYPE.TIME
  | typeof INPUT_TYPE.SECRET
>;

export type NumericInputType =
  | typeof INPUT_TYPE.NUMBER
  | typeof INPUT_TYPE.CURRENCY;

export type DateInputType =
  | typeof INPUT_TYPE.DATE
  | typeof INPUT_TYPE.DATE_RANGE
  | typeof INPUT_TYPE.DATE_TIME;

export type PhoneNumberInputType = typeof INPUT_TYPE.PHONE_NUMBER;
