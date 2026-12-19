import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { DialogSurface } from "../../components/dialogSurface";
import { DIALOG_SIDE } from "../../constants/dialog.side";
import { DIALOG_TYPE } from "../../constants/dialog.type";
import { getDialogTemplateLayoutConfig } from "./helpers/dialogTemplate.layoutConfig";
import { DIALOG_TEMPLATE_BASE_CLASSES } from "./styles/dialogTemplate.base";
export const DialogTemplate = (props) => {
    const { contentClassName, side = DIALOG_SIDE.BOTTOM, type = DIALOG_TYPE.MODAL, ...rest } = props;
    const breakpoint = useBreakpoint();
    const layoutConfig = getDialogTemplateLayoutConfig(breakpoint, type, side);
    const className = cn(DIALOG_TEMPLATE_BASE_CLASSES, layoutConfig.className, contentClassName);
    return _jsx(DialogSurface, { ...rest, contentClassName: className });
};
