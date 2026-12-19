import type { InjectAsyncStore } from "./types/injectAsyncStore";

export const injectAsyncStore: InjectAsyncStore = (registry, definition) => {
  registry.register(definition);
  return () => registry.unregister(definition.id);
};
