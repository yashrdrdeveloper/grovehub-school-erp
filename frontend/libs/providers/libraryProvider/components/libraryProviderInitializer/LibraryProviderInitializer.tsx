import type React from "react";
import { LibraryProviderLoader } from "../libraryProviderLoader";
import { useLibraryProviderInitialization } from "../../hooks/useLibraryProviderInitialization";
import type { LibraryProviderInitializerProps } from "./types/libraryProviderInitializer.props";

export const LibraryProviderInitializer = (props: LibraryProviderInitializerProps): React.JSX.Element => {
  const { children, loader } = props;
  const initialized = useLibraryProviderInitialization();

  if (!initialized) return <>{loader ?? <LibraryProviderLoader />}</>;
  return <>{children}</>;
};
