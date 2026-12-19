import { useCallback, useEffect, useRef, useState } from "react";
import type React from "react";
import type {
  SearchInputValue,
  UseSearchInputValueInput,
} from "./types/useSearchInputValue.props";
import { useDebounce } from "../../../../../../hooks/useDebounce";

export const useSearchInputValue = (
  input: UseSearchInputValueInput,
): SearchInputValue => {
  const { debounceMs, onSearchChange } = input;
  const [value, setValue] = useState("");
  const { value: debouncedValue } = useDebounce(value, debounceMs);
  const onSearchChangeRef = useRef(onSearchChange);

  const handleChange: React.ChangeEventHandler<HTMLInputElement> = useCallback(
    (event) => {
      const { currentTarget } = event;
      const { value: nextValue } = currentTarget;
      setValue(nextValue);
    },
    [],
  );

  const clearSearch = useCallback((): void => {
    setValue("");
  }, []);

  const updateSearchChangeRef = useCallback((): void => {
    onSearchChangeRef.current = onSearchChange;
  }, [onSearchChange]);

  const notifySearchChange = useCallback((nextSearchText: string): void => {
    onSearchChangeRef.current(nextSearchText);
  }, []);

  useEffect(updateSearchChangeRef, [updateSearchChangeRef]);

  useEffect(
    () => notifySearchChange(debouncedValue),
    [debouncedValue, notifySearchChange],
  );

  return { clearSearch, handleChange, value };
};
