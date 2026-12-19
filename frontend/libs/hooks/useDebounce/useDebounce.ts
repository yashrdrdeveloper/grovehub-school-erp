import { useEffect, useState } from "react";
import type { UseDebounce } from "../types/useDebounce";

export const useDebounce: UseDebounce = (value, delayMs) => {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(value), Math.max(0, delayMs));
    return () => window.clearTimeout(timer);
  }, [delayMs, value]);
  return debounced;
};
