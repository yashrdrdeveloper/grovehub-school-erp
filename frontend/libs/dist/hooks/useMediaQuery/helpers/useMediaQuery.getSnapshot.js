export const getMediaQuerySnapshot = (query) => {
    return typeof window !== "undefined" && Boolean(window.matchMedia?.(query).matches);
};
