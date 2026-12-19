import { useCallback, useEffect, useRef, useState } from "react";
import { useDebounce } from "../../../../../../hooks/useDebounce";
export const useSearchInputValue = (input) => {
    const { debounceMs, onSearchChange } = input;
    const [value, setValue] = useState("");
    const { value: debouncedValue } = useDebounce(value, debounceMs);
    const onSearchChangeRef = useRef(onSearchChange);
    const handleChange = useCallback((event) => {
        const { currentTarget } = event;
        const { value: nextValue } = currentTarget;
        setValue(nextValue);
    }, []);
    const clearSearch = useCallback(() => {
        setValue("");
    }, []);
    const updateSearchChangeRef = useCallback(() => {
        onSearchChangeRef.current = onSearchChange;
    }, [onSearchChange]);
    const notifySearchChange = useCallback((nextSearchText) => {
        onSearchChangeRef.current(nextSearchText);
    }, []);
    useEffect(updateSearchChangeRef, [updateSearchChangeRef]);
    useEffect(() => notifySearchChange(debouncedValue), [debouncedValue, notifySearchChange]);
    return { clearSearch, handleChange, value };
};
