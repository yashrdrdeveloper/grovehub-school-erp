import { isEqual } from "./isEqual";
import type { IsNotEqual } from "./types/isNotEqual";

export const isNotEqual: IsNotEqual = <Value>(left: Value, right: Value): boolean => !isEqual(left, right);
