import { jsx as _jsx } from "react/jsx-runtime";
import { createContext, useState } from "react";
import { createStoreRegistry } from "../../helpers/redux.createStoreRegistry";
export const StoreRegistryContext = createContext(null);
export const ReduxProvider = (props) => {
    const { children, registry } = props;
    const [defaultRegistry] = useState(createStoreRegistry);
    const activeRegistry = registry ?? defaultRegistry;
    return _jsx(StoreRegistryContext.Provider, { value: activeRegistry, children: children });
};
