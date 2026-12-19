import forEach from "lodash/forEach";
import type { SubscribeToLibraryProviderInitialization } from "./types/libraryProvider.initialization";

const subscribers = new Set<() => void>();
let initialized = false;

const notifySubscriber = (subscriber: () => void): void => {
  subscriber();
};

export const getLibraryProviderInitializedSnapshot = (): boolean => initialized;

export const subscribeToLibraryProviderInitialization: SubscribeToLibraryProviderInitialization = (subscriber) => {
  subscribers.add(subscriber);
  return () => subscribers.delete(subscriber);
};

export const setLibraryProviderInitialized = (value: boolean): void => {
  initialized = value;
  forEach([...subscribers], notifySubscriber);
};
