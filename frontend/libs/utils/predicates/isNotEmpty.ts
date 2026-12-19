import { isEmpty } from "./isEmpty";
import type { IsNotEmpty } from "./types/isNotEmpty";

export const isNotEmpty: IsNotEmpty = (value): boolean => !isEmpty(value);
