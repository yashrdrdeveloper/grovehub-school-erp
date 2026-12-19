import { resolveControllableStateValue } from "./useControllableState.resolveValue";
import type { ApplyControllableStateValue } from "./types/useControllableState.applyValue";

export const applyControllableStateValue: ApplyControllableStateValue = (
  next,
  current,
  controlled,
  setInternal,
  onChange,
) => {
  const resolved = resolveControllableStateValue(next, current);
  if (!controlled) setInternal(resolved);
  if (!Object.is(current, resolved) && onChange !== undefined) onChange(resolved);
};
