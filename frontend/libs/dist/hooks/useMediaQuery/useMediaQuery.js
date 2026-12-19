import { useCallback, useSyncExternalStore } from "react";
const subscribeToQuery = (query, listener) => {
    if (typeof window === "undefined" || !window.matchMedia)
        return () => undefined;
    const mediaQuery = window.matchMedia(query);
    mediaQuery.addEventListener("change", listener);
    return () => mediaQuery.removeEventListener("change", listener);
};
const getQuerySnapshot = (query) => {
    return typeof window !== "undefined" && Boolean(window.matchMedia?.(query).matches);
};
export const useMediaQuery = (query) => {
    const subscribe = useCallback((listener) => subscribeToQuery(query, listener), [query]);
    const getSnapshot = useCallback(() => getQuerySnapshot(query), [query]);
    return useSyncExternalStore(subscribe, getSnapshot, () => false);
};
