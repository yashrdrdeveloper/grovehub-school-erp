import type React from "react";
import type { ReduxProviderProps } from "./types/reduxProvider.props";
import type { StoreRegistry } from "../../types/storeApi";
export declare const StoreRegistryContext: React.Context<StoreRegistry | null>;
export declare const ReduxProvider: (props: ReduxProviderProps) => React.JSX.Element;
