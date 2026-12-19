import { useEffect, useState } from "react";
export const useDebounce = (value, delayMs) => {
    const [debounced, setDebounced] = useState(value);
    useEffect(() => {
        const timer = window.setTimeout(() => setDebounced(value), Math.max(0, delayMs));
        return () => window.clearTimeout(timer);
    }, [delayMs, value]);
    return debounced;
};
