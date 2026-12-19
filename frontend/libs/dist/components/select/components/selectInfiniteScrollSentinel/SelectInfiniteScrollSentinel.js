import { jsx as _jsx } from "react/jsx-runtime";
import { useEffect, useRef } from "react";
export const SelectInfiniteScrollSentinel = (props) => {
    const { enabled, onLoadMore } = props;
    const sentinelRef = useRef(null);
    useEffect(() => {
        const sentinel = sentinelRef.current;
        if (!enabled || sentinel === null)
            return undefined;
        const observer = new IntersectionObserver(handleIntersection(onLoadMore), {
            rootMargin: "0px 0px 120px 0px",
        });
        observer.observe(sentinel);
        return () => observer.disconnect();
    }, [enabled, onLoadMore]);
    if (!enabled)
        return null;
    return _jsx("div", { "aria-hidden": "true", className: "h-px w-full", ref: sentinelRef });
};
const handleIntersection = (onLoadMore) => {
    return (entries) => {
        const isIntersecting = entries.some((entry) => entry.isIntersecting);
        if (isIntersecting)
            onLoadMore();
    };
};
