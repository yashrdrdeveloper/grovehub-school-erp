import { useCallback, useState } from "react";
import type { UseControllableState, UseControllableStateOptions } from "../types/useControllableState";

export const useControllableState: UseControllableState = <Value,>(options: UseControllableStateOptions<Value>) => {
  const { defaultValue, onChange, value } = options;
  const [internal, setInternal] = useState(defaultValue);
  const controlled = value !== undefined;
  const current = controlled ? value : internal;
  const setValue = useCallback((next: Value | ((previous: Value) => Value)) => {
    const resolved = typeof next === "function" ? (next as (previous: Value) => Value)(current) : next;
    if (!controlled) setInternal(resolved);
    if (!Object.is(current, resolved)) onChange?.(resolved);
  }, [controlled, current, onChange]);
  return [current, setValue] as const;
};
