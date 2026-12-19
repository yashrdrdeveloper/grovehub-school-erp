import type { IsEqual } from "./types/isEqual";

export const isEqual: IsEqual = <Value>(left: Value, right: Value): boolean => Object.is(left, right);
