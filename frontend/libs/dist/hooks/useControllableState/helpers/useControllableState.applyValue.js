import { resolveControllableStateValue } from "./useControllableState.resolveValue";
export const applyControllableStateValue = (next, current, controlled, setInternal, onChange) => {
    const resolved = resolveControllableStateValue(next, current);
    if (!controlled)
        setInternal(resolved);
    if (!Object.is(current, resolved) && onChange !== undefined)
        onChange(resolved);
};
