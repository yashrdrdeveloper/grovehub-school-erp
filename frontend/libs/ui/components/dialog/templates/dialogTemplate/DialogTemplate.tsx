import type React from "react";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { DialogSurface } from "../../components/dialogSurface";
import { DIALOG_SIDE } from "../../constants/dialog.side";
import { DIALOG_TYPE } from "../../constants/dialog.type";
import { getDialogTemplateLayoutConfig } from "./helpers/dialogTemplate.layoutConfig";
import { DIALOG_TEMPLATE_BASE_CLASSES } from "./styles/dialogTemplate.base";
import type { DialogTemplateProps } from "./types/dialogTemplate.props";

export const DialogTemplate = (props: DialogTemplateProps): React.JSX.Element => {
  const { contentClassName, side = DIALOG_SIDE.BOTTOM, type = DIALOG_TYPE.MODAL, ...rest } = props;
  const breakpoint = useBreakpoint();
  const layoutConfig = getDialogTemplateLayoutConfig(breakpoint, type, side);
  const className = cn(DIALOG_TEMPLATE_BASE_CLASSES, layoutConfig.className, contentClassName);

  return <DialogSurface {...rest} contentClassName={className} />;
};
