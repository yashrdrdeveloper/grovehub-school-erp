import { useCallback, useState } from "react";
import { applyControllableStateValue } from "./helpers/useControllableState.applyValue";
export const useControllableState = (options) => {
    const { defaultValue, onChange, value } = options;
    const [internal, setInternal] = useState(defaultValue);
    const controlled = value !== undefined;
    const current = controlled ? value : internal;
    const setValue = useCallback((next) => {
        applyControllableStateValue(next, current, controlled, setInternal, onChange);
    }, [controlled, current, onChange]);
    return [current, setValue];
};
