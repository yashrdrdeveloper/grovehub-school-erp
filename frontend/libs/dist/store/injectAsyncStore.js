export const injectAsyncStore = (registry, definition) => {
    registry.register(definition);
    return () => registry.unregister(definition.id);
};
