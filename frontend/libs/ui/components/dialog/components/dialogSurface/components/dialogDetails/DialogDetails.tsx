import type React from "react";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { DialogDescriptionText } from "../dialogDescriptionText";
import { DIALOG_HEADER_CLASSES, DIALOG_TITLE_CLASSES } from "../../styles/dialogSurface.classes";
import type { DialogDetailsProps } from "./types/dialogDetails.props";

export const DialogDetails = (props: DialogDetailsProps): React.JSX.Element => {
  const { description, title } = props;

  return (
    <div className={DIALOG_HEADER_CLASSES}>
      <DialogPrimitive.Title className={DIALOG_TITLE_CLASSES}>{title}</DialogPrimitive.Title>
      <DialogDescriptionText description={description} />
    </div>
  );
};
