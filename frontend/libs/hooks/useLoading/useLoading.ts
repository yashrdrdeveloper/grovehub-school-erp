import { useCallback, useState } from "react";
import type { UseLoading } from "./types/useLoading";

export const useLoading: UseLoading = (initialLoading = false) => {
  const [isLoading, setIsLoading] = useState(initialLoading);

  const setLoading = useCallback(() => setIsLoading(true), []);
  const setLoaded = useCallback(() => setIsLoading(false), []);

  return [isLoading, setLoading, setLoaded] as const;
};
