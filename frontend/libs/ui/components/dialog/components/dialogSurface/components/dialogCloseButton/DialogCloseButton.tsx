import type React from "react";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { XIcon } from "lucide-react";
import { __ } from "../../../../../../../i18n/translate";
import { Button, BUTTON_VARIANT } from "../../../../../button";
import { CONTROL_SIZE } from "../../../../../types/controlSize";
import { DIALOG_CLOSE_LABEL } from "../../../../constants/dialog.labels";
import type { DialogCloseButtonProps } from "./types/dialogCloseButton.props";

import {
  DIALOG_CLOSE_BUTTON_CLASSES,
  DIALOG_SCREEN_READER_CLASSES,
} from "../../styles/dialogSurface.classes";

export const DialogCloseButton = (props: DialogCloseButtonProps): React.JSX.Element => {
  const { label = DIALOG_CLOSE_LABEL } = props;

  return (
    <DialogPrimitive.Close asChild>
      <Button className={DIALOG_CLOSE_BUTTON_CLASSES} size={CONTROL_SIZE.SM} variant={BUTTON_VARIANT.GHOST}>
        <XIcon />
        <span className={DIALOG_SCREEN_READER_CLASSES}>{__(label)}</span>
      </Button>
    </DialogPrimitive.Close>
  );
};
