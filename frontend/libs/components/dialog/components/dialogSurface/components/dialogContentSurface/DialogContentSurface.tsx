import type React from "react";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { DialogActions } from "../dialogActions";
import { DialogCloseButton } from "../dialogCloseButton";
import { DialogDetails } from "../dialogDetails";
import { DIALOG_OVERLAY_CLASSES } from "../../styles/dialogSurface.classes";
import type { DialogContentSurfaceProps } from "./types/dialogContentSurface.props";

export const DialogContentSurface = (props: DialogContentSurfaceProps): React.JSX.Element => {
  const { actions, children, closeLabel, contentClassName, description, onClose, title } = props;

  return (
    <DialogPrimitive.Portal>
      <DialogPrimitive.Overlay className={DIALOG_OVERLAY_CLASSES} />
      <DialogPrimitive.Content className={contentClassName}>
        <DialogDetails description={description} title={title} />
        {children}
        <DialogActions actions={actions} />
        <DialogCloseButton label={closeLabel} onClose={onClose} />
      </DialogPrimitive.Content>
    </DialogPrimitive.Portal>
  );
};
