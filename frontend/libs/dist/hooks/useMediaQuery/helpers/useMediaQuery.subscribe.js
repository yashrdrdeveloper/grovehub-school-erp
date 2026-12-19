export const subscribeToMediaQuery = (query, listener) => {
    if (typeof window === "undefined" || !window.matchMedia)
        return () => undefined;
    const mediaQuery = window.matchMedia(query);
    mediaQuery.addEventListener("change", listener);
    return () => mediaQuery.removeEventListener("change", listener);
};
