import { jsx as _jsx } from "react/jsx-runtime";
import { createContext, useState } from "react";
import { createStoreRegistry } from "../../storeRegistry";
export const StoreRegistryContext = createContext(null);
export const StoreProvider = (props) => {
    const { children, registry } = props;
    const [defaultRegistry] = useState(createStoreRegistry);
    return _jsx(StoreRegistryContext.Provider, { value: registry ?? defaultRegistry, children: children });
};
