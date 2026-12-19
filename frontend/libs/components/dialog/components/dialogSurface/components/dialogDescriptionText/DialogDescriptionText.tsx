import type React from "react";
import _isUndefined from "lodash/isUndefined";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { DIALOG_DESCRIPTION_CLASSES } from "../../styles/dialogSurface.classes";
import type { DialogDescriptionTextProps } from "./types/dialogDescriptionText.props";

export const DialogDescriptionText = (props: DialogDescriptionTextProps): React.JSX.Element | null => {
  const { description } = props;

  if (_isUndefined(description)) {
    return null;
  }

  return <DialogPrimitive.Description className={DIALOG_DESCRIPTION_CLASSES}>{description}</DialogPrimitive.Description>;
};
