import { useCallback, useState } from "react";
export const useLoading = (initialLoading = false) => {
    const [isLoading, setIsLoading] = useState(initialLoading);
    const setLoading = useCallback(() => setIsLoading(true), []);
    const setLoaded = useCallback(() => setIsLoading(false), []);
    return [isLoading, setLoading, setLoaded];
};
