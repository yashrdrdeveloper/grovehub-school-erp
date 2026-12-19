import type { Dispatch, SetStateAction } from "react";

export type ApplyControllableStateValue = <Value>(
  next: Value | ((previous: Value) => Value),
  current: Value,
  controlled: boolean,
  setInternal: Dispatch<SetStateAction<Value>>,
  onChange: ((value: Value) => void) | undefined,
) => void;
