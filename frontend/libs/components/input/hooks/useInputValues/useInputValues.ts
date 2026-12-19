import { useEffect, useRef, useState } from "react";
import _isEqual from "lodash/isEqual";
import _isUndefined from "lodash/isUndefined";
import { useDebounce } from "../../../../hooks/useDebounce";
import type {
  InputValuesState,
  UseInputValuesProps,
} from "../types/useInputValues.props";

export const useInputValues = <TValue,>(
  props: UseInputValuesProps<TValue>,
): InputValuesState<TValue> => {
  const {
    debounceMs,
    defaultValue,
    isDebounced = false,
    onDebouncedValueChange,
    onValueChange,
    value,
  } = props;
  const initialValue = _isUndefined(value) ? defaultValue : value;
  const [internalValue, setInternalValue] = useState(initialValue);
  const currentValue = _isUndefined(value) ? internalValue : value;
  const { value: debouncedValue } = useDebounce(currentValue, debounceMs);
  const previousDebouncedValue = useRef(initialValue);

  useEffect(() => {
    if (!isDebounced || _isEqual(previousDebouncedValue.current, debouncedValue)) {
      return;
    }

    previousDebouncedValue.current = debouncedValue;
    onDebouncedValueChange?.(debouncedValue);
  }, [debouncedValue, isDebounced, onDebouncedValueChange]);

  const setValue = (nextValue: TValue): void => {
    if (_isUndefined(value)) {
      setInternalValue(nextValue);
    }

    onValueChange?.(nextValue);
  };
  const clearValue = (): void => setValue(defaultValue);

  return { clearValue, setValue, value: currentValue };
};
