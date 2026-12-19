export const scheduleAsyncOptionsSearch = (handleOptionSearch, cancelOptionSearch) => {
    const timeoutId = globalThis.setTimeout(() => {
        void handleOptionSearch();
    }, 0);
    return () => {
        globalThis.clearTimeout(timeoutId);
        cancelOptionSearch();
    };
};
