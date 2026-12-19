import forEach from "lodash/forEach";
const listeners = new Set();
const notifyListeners = () => {
    forEach([...listeners], notifyListener);
};
const notifyListener = (listener) => {
    listener();
};
export const subscribeToViewport = (listener) => {
    if (typeof window === "undefined")
        return () => undefined;
    listeners.add(listener);
    if (listeners.size === 1)
        window.addEventListener("resize", notifyListeners);
    return () => {
        listeners.delete(listener);
        if (listeners.size === 0)
            window.removeEventListener("resize", notifyListeners);
    };
};
