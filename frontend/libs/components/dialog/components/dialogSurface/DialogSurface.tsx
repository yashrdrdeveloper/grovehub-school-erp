import type React from "react";
import _isUndefined from "lodash/isUndefined";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { DialogContentSurface } from "./components/dialogContentSurface";
import type { DialogSurfaceProps } from "./types/dialogSurface.props";

export const DialogSurface = (props: DialogSurfaceProps): React.JSX.Element => {
  const { actions, children, closeLabel, contentClassName, description, onOpenChange, open, title, trigger } = props;
  const closeDialog = (): void => onOpenChange(false);
  const content = (
    <DialogContentSurface
      actions={actions}
      children={children}
      closeLabel={closeLabel}
      contentClassName={contentClassName ?? ""}
      description={description}
      onClose={closeDialog}
      title={title}
    />
  );

  if (_isUndefined(trigger)) {
    return (
      <DialogPrimitive.Root onOpenChange={onOpenChange} open={open}>
        {content}
      </DialogPrimitive.Root>
    );
  }

  return (
    <DialogPrimitive.Root onOpenChange={onOpenChange} open={open}>
      <DialogPrimitive.Trigger asChild>{trigger}</DialogPrimitive.Trigger>
      {content}
    </DialogPrimitive.Root>
  );
};
