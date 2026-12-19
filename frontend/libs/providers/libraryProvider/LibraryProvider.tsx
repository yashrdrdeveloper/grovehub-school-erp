import type React from "react";
import { LocalizationProvider } from "../localizationProvider";
import { QueryProvider } from "../queryProvider";
import { ReduxProvider } from "../../packages/redux/providers/reduxProvider";
import { Theme } from "../../components/theme";
import { LibraryProviderInitializer } from "./components/libraryProviderInitializer";
import type { LibraryProviderProps } from "./types/libraryProvider.props";

export const LibraryProvider = (props: LibraryProviderProps): React.JSX.Element => {
  const { children, loader, localization = {}, query = {}, store = {}, theme = {} } = props;

  return (
    <Theme {...theme}>
      <LocalizationProvider {...localization}>
        <QueryProvider {...query}>
          <ReduxProvider {...store}>
            <LibraryProviderInitializer loader={loader}>{children}</LibraryProviderInitializer>
          </ReduxProvider>
        </QueryProvider>
      </LocalizationProvider>
    </Theme>
  );
};
