import { useEffect, useRef } from "react";
import type React from "react";
import type { SelectInfiniteScrollSentinelProps } from "./types/selectInfiniteScrollSentinel.props";

export const SelectInfiniteScrollSentinel: React.FC<
  SelectInfiniteScrollSentinelProps
> = (props) => {
  const { enabled, onLoadMore } = props;
  const sentinelRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const sentinel = sentinelRef.current;
    if (!enabled || sentinel === null) return undefined;

    const observer = new IntersectionObserver(handleIntersection(onLoadMore), {
      rootMargin: "0px 0px 120px 0px",
    });
    observer.observe(sentinel);

    return () => observer.disconnect();
  }, [enabled, onLoadMore]);

  if (!enabled) return null;

  return <div aria-hidden="true" className="h-px w-full" ref={sentinelRef} />;
};

const handleIntersection = (
  onLoadMore: () => void,
): IntersectionObserverCallback => {
  return (entries) => {
    const isIntersecting = entries.some((entry) => entry.isIntersecting);
    if (isIntersecting) onLoadMore();
  };
};
