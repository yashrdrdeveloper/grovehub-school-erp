import { jsx as _jsx, Fragment as _Fragment } from "react/jsx-runtime";
import { LibraryProviderLoader } from "../libraryProviderLoader";
import { useLibraryProviderInitialization } from "../../hooks/useLibraryProviderInitialization";
export const LibraryProviderInitializer = (props) => {
    const { children, loader } = props;
    const initialized = useLibraryProviderInitialization();
    if (!initialized)
        return _jsx(_Fragment, { children: loader ?? _jsx(LibraryProviderLoader, {}) });
    return _jsx(_Fragment, { children: children });
};
