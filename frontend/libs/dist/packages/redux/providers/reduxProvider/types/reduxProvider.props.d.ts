import type React from "react";
import type { StoreRegistry } from "../../../types/storeApi";
export interface ReduxProviderProps {
    children: React.ReactNode;
    registry?: StoreRegistry;
}
