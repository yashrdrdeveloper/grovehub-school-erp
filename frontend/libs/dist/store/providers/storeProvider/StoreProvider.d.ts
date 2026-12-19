import type React from "react";
import type { StoreRegistry } from "../../types/storeApi";
export declare const StoreRegistryContext: React.Context<StoreRegistry | null>;
export interface StoreProviderProps {
    children: React.ReactNode;
    registry?: StoreRegistry;
}
export declare const StoreProvider: (props: StoreProviderProps) => React.JSX.Element;
