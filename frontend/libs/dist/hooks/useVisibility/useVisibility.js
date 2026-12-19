import { useCallback, useState } from "react";
export const useVisibility = (initialVisibility = false) => {
    const [isVisible, setIsVisible] = useState(initialVisibility);
    const show = useCallback(() => setIsVisible(true), []);
    const hide = useCallback(() => setIsVisible(false), []);
    return [isVisible, show, hide];
};
