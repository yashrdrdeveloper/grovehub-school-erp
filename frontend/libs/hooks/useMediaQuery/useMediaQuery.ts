import { useCallback, useSyncExternalStore } from "react";
import type { UseMediaQuery } from "../types/useMediaQuery";

const subscribeToQuery = (query: string, listener: () => void): (() => void) => {
  if (typeof window === "undefined" || !window.matchMedia) return () => undefined;
  const mediaQuery = window.matchMedia(query);
  mediaQuery.addEventListener("change", listener);
  return () => mediaQuery.removeEventListener("change", listener);
};

const getQuerySnapshot = (query: string): boolean => {
  return typeof window !== "undefined" && Boolean(window.matchMedia?.(query).matches);
};

export const useMediaQuery: UseMediaQuery = (query) => {
  const subscribe = useCallback((listener: () => void) => subscribeToQuery(query, listener), [query]);
  const getSnapshot = useCallback(() => getQuerySnapshot(query), [query]);
  return useSyncExternalStore(subscribe, getSnapshot, () => false);
};
