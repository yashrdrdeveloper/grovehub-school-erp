import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { XIcon } from "lucide-react";
import { __ } from "../../../../../../../i18n/translate";
import { Button, BUTTON_VARIANT } from "../../../../../button";
import { CONTROL_SIZE } from "../../../../../types/controlSize";
import { DIALOG_CLOSE_LABEL } from "../../../../constants/dialog.labels";
import { DIALOG_CLOSE_BUTTON_CLASSES, DIALOG_SCREEN_READER_CLASSES, } from "../../styles/dialogSurface.classes";
export const DialogCloseButton = () => {
    return (_jsx(DialogPrimitive.Close, { asChild: true, children: _jsxs(Button, { className: DIALOG_CLOSE_BUTTON_CLASSES, size: CONTROL_SIZE.SM, variant: BUTTON_VARIANT.GHOST, children: [_jsx(XIcon, {}), _jsx("span", { className: DIALOG_SCREEN_READER_CLASSES, children: __(DIALOG_CLOSE_LABEL) })] }) }));
};
