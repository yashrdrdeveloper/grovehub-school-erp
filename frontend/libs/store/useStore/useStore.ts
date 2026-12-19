import { useCallback, useContext, useMemo, useSyncExternalStore } from "react";
import { StoreRegistryContext } from "../providers/storeProvider/StoreProvider";
import type { UseStore } from "../types/useStore";

export const useStore: UseStore = (definition) => {
  const registry = useContext(StoreRegistryContext);
  if (!registry) throw new Error("useStore must be used within StoreProvider");
  const subscribe = useCallback((listener: () => void) => registry.subscribe(definition.id, listener), [definition.id, registry]);
  const getSnapshot = useCallback(() => registry.getState(definition.id), [definition.id, registry]);
  const unknownState = useSyncExternalStore(subscribe, getSnapshot, () => undefined);
  if (!definition.isState(unknownState)) throw new Error(`Store ${definition.id} is not registered before use`);
  const dispatch = useCallback((action: Parameters<typeof definition.reducer>[1]) => registry.dispatch(action), [definition, registry]);
  return useMemo(() => ({ state: unknownState, dispatch }), [dispatch, unknownState]);
};
