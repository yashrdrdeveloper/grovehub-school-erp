import forEach from "lodash/forEach";
const subscribers = new Set();
let initialized = false;
const notifySubscriber = (subscriber) => {
    subscriber();
};
export const getLibraryProviderInitializedSnapshot = () => initialized;
export const subscribeToLibraryProviderInitialization = (subscriber) => {
    subscribers.add(subscriber);
    return () => subscribers.delete(subscriber);
};
export const setLibraryProviderInitialized = (value) => {
    initialized = value;
    forEach([...subscribers], notifySubscriber);
};
