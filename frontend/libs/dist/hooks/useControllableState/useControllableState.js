import { useCallback, useState } from "react";
export const useControllableState = (options) => {
    const { defaultValue, onChange, value } = options;
    const [internal, setInternal] = useState(defaultValue);
    const controlled = value !== undefined;
    const current = controlled ? value : internal;
    const setValue = useCallback((next) => {
        const resolved = typeof next === "function" ? next(current) : next;
        if (!controlled)
            setInternal(resolved);
        if (!Object.is(current, resolved))
            onChange?.(resolved);
    }, [controlled, current, onChange]);
    return [current, setValue];
};
