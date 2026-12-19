import debounce from "lodash/debounce";
import type { Dispatch, SetStateAction } from "react";
import type { CreateDebouncedUpdater } from "./types/useDebounce.createUpdater";

const createUpdateValue = <Value,>(setValue: Dispatch<SetStateAction<Value>>) => {
  function updateValue(value: Value): void {
    setValue(value);
  }
  return updateValue;
};

export const createDebouncedUpdater: CreateDebouncedUpdater = (setValue, delayMs) =>
  debounce(createUpdateValue(setValue), Math.max(0, delayMs));
