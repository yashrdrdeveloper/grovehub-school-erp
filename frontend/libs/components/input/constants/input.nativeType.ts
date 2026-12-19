import { INPUT_TYPE } from "./input.type";
import type { StandardInputType } from "./types/input.type";

export const INPUT_NATIVE_TYPE_BY_TYPE: Record<StandardInputType, string> = {
  [INPUT_TYPE.TEXT]: "text",
  [INPUT_TYPE.EMAIL]: "email",
  [INPUT_TYPE.SEARCH]: "search",
  [INPUT_TYPE.URL]: "url",
};

export const INPUT_NATIVE_TEXT_TYPE = "text";

export const INPUT_SECRET_NATIVE_TYPE = "password";

export const INPUT_TIME_NATIVE_TYPE = "time";

export const INPUT_DATE_TIME_NATIVE_TYPE = "datetime-local";

export const INPUT_PHONE_NATIVE_TYPE = "tel";
