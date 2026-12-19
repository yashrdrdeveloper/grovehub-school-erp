import type React from "react";
import { DialogTemplate } from "./templates/dialogTemplate";
import type { DialogProps } from "./types/dialog.props";

export const Dialog: React.FC<DialogProps> = (props) => {
  return <DialogTemplate {...props} />;
};
