import type React from "react";
import type { LocalizationProviderProps } from "../../localizationProvider/types/localizationProvider.props";
import type { QueryProviderProps } from "../../queryProvider/types/queryProvider.props";
import type { ReduxProviderProps } from "../../../packages/redux/providers/reduxProvider/types/reduxProvider.props";
import type { ThemeProps } from "../../themeProvider/types/themeProvider.props";
export interface LibraryProviderProps {
    children: React.ReactNode;
    loader?: React.ReactNode;
    localization?: Omit<LocalizationProviderProps, "children">;
    query?: Omit<QueryProviderProps, "children">;
    store?: Omit<ReduxProviderProps, "children">;
    theme?: Omit<ThemeProps, "children">;
}
