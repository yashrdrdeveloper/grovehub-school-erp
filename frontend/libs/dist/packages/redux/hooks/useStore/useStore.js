import { useCallback, useContext, useMemo, useSyncExternalStore } from "react";
import { StoreRegistryContext } from "../../providers/reduxProvider/ReduxProvider";
export const useStore = (definition) => {
    const registry = useContext(StoreRegistryContext);
    if (!registry)
        throw new Error("useStore must be used within ReduxProvider");
    const subscribe = useCallback((listener) => registry.subscribe(definition.id, listener), [definition.id, registry]);
    const getSnapshot = useCallback(() => registry.getState(definition.id), [definition.id, registry]);
    const unknownState = useSyncExternalStore(subscribe, getSnapshot, () => undefined);
    if (!definition.isState(unknownState))
        throw new Error(`Store ${definition.id} is not registered before use`);
    const dispatch = useCallback((action) => registry.dispatch(action), [definition, registry]);
    return useMemo(() => ({ state: unknownState, dispatch }), [dispatch, unknownState]);
};
