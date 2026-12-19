import { useCallback, useSyncExternalStore } from "react";
import { getMediaQuerySnapshot } from "./helpers/useMediaQuery.getSnapshot";
import { subscribeToMediaQuery } from "./helpers/useMediaQuery.subscribe";
export const useMediaQuery = (query) => {
    const subscribe = useCallback((listener) => subscribeToMediaQuery(query, listener), [query]);
    const getSnapshot = useCallback(() => getMediaQuerySnapshot(query), [query]);
    return useSyncExternalStore(subscribe, getSnapshot, () => false);
};
