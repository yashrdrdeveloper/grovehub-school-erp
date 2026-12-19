import { createContext, useState } from "react";
import type React from "react";
import { createStoreRegistry } from "../../storeRegistry";
import type { StoreRegistry } from "../../types/storeApi";

export const StoreRegistryContext = createContext<StoreRegistry | null>(null);

export interface StoreProviderProps {
  children: React.ReactNode;
  registry?: StoreRegistry;
}

export const StoreProvider = (props: StoreProviderProps): React.JSX.Element => {
  const { children, registry } = props;
  const [defaultRegistry] = useState(createStoreRegistry);
  return <StoreRegistryContext.Provider value={registry ?? defaultRegistry}>{children}</StoreRegistryContext.Provider>;
};
