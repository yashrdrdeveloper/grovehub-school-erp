import type React from "react";
import { DevicePreviewPage } from "./pages/devicePreview";
import { LibraryPage } from "./pages/library/LibraryPage";

export const LibraryApp: React.FC = () => {
  const isDevicePreview = new URLSearchParams(window.location.search).has("devicePreview");

  if (isDevicePreview) return <DevicePreviewPage />;

  return <LibraryPage />;
};
