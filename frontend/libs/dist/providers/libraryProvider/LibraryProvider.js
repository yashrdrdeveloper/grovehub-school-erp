import { jsx as _jsx } from "react/jsx-runtime";
import { LocalizationProvider } from "../localizationProvider";
import { QueryProvider } from "../queryProvider";
import { ReduxProvider } from "../../packages/redux/providers/reduxProvider";
import { Theme } from "../../components/theme";
import { LibraryProviderInitializer } from "./components/libraryProviderInitializer";
export const LibraryProvider = (props) => {
    const { children, loader, localization = {}, query = {}, store = {}, theme = {} } = props;
    return (_jsx(Theme, { ...theme, children: _jsx(LocalizationProvider, { ...localization, children: _jsx(QueryProvider, { ...query, children: _jsx(ReduxProvider, { ...store, children: _jsx(LibraryProviderInitializer, { loader: loader, children: children }) }) }) }) }));
};
