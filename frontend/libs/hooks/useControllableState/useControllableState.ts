import { useCallback, useState } from "react";
import { applyControllableStateValue } from "./helpers/useControllableState.applyValue";
import type { UseControllableState, UseControllableStateOptions } from "./types/useControllableState";

export const useControllableState: UseControllableState = <Value,>(options: UseControllableStateOptions<Value>) => {
  const { defaultValue, onChange, value } = options;
  const [internal, setInternal] = useState(defaultValue);

  const controlled = value !== undefined;
  const current = controlled ? value : internal;
  const setValue = useCallback((next: Value | ((previous: Value) => Value)) => {
    applyControllableStateValue(next, current, controlled, setInternal, onChange);
  }, [controlled, current, onChange]);
  return [current, setValue] as const;
};
