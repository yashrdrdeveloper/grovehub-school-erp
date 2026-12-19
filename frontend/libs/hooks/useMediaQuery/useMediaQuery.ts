import { useCallback, useSyncExternalStore } from "react";
import { getMediaQuerySnapshot } from "./helpers/useMediaQuery.getSnapshot";
import { subscribeToMediaQuery } from "./helpers/useMediaQuery.subscribe";
import type { UseMediaQuery } from "./types/useMediaQuery";

export const useMediaQuery: UseMediaQuery = (query) => {
  const subscribe = useCallback(
    (listener: () => void) => subscribeToMediaQuery(query, listener),
    [query]
  );
  const getSnapshot = useCallback(() => getMediaQuerySnapshot(query), [query]);

  return useSyncExternalStore(subscribe, getSnapshot, () => false);
};
