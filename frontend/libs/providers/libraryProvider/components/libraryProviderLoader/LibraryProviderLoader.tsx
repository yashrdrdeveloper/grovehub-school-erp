import type React from "react";
import { Spinner, SPINNER_SIZE } from "../../../../components/spinner";

export const LibraryProviderLoader = (): React.JSX.Element => (
  <div className="flex min-h-screen items-center justify-center">
    <Spinner label="Initializing UI library" size={SPINNER_SIZE.MD} />
  </div>
);
