import { createContext, useState } from "react";
import type React from "react";
import { createStoreRegistry } from "../../helpers/redux.createStoreRegistry";
import type { ReduxProviderProps } from "./types/reduxProvider.props";
import type { StoreRegistry } from "../../types/storeApi";

export const StoreRegistryContext = createContext<StoreRegistry | null>(null);

export const ReduxProvider = (props: ReduxProviderProps): React.JSX.Element => {
  const { children, registry } = props;
  const [defaultRegistry] = useState(createStoreRegistry);
  const activeRegistry = registry ?? defaultRegistry;

  return <StoreRegistryContext.Provider value={activeRegistry}>{children}</StoreRegistryContext.Provider>;
};
