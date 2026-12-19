import { useCallback, useEffect, useMemo, useState } from "react";
import { createDebouncedUpdater } from "./helpers/useDebounce.createUpdater";
import type { UseDebounce } from "./types/useDebounce";

export const useDebounce: UseDebounce = (value, delayMs) => {
  const [debounced, setDebounced] = useState(value);
  const updater = useMemo(() => createDebouncedUpdater(setDebounced, delayMs), [delayMs]);
  const cancel = useCallback(() => updater.cancel(), [updater]);

  useEffect(() => {
    updater(value);
    return cancel;
  }, [cancel, updater, value]);

  return useMemo(() => ({ value: debounced, cancel }), [cancel, debounced]);
};
