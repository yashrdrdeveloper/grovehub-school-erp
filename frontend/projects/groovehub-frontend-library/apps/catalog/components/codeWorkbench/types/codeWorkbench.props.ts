import type { Device } from "../../../constants/types/device";
import type { LibraryEntry } from "../../../constants/types/library.entry";

export interface CodeWorkbenchProps {
  code: string;
  device: Device;
  entry: LibraryEntry;
  onCodeChange: (code: string) => void;
  theme: "dark" | "light";
  version: number;
}
