import isFunction from "lodash/isFunction";
import type { ResolveControllableStateValue } from "./types/useControllableState.resolveValue";

export const resolveControllableStateValue: ResolveControllableStateValue = <Value,>(
  next: Value | ((previous: Value) => Value),
  current: Value,
): Value => {
  if (isFunction(next)) return (next as (previous: Value) => Value)(current);
  return next;
};
