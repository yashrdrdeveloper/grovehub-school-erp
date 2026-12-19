import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { DialogActions } from "../dialogActions";
import { DialogCloseButton } from "../dialogCloseButton";
import { DialogDetails } from "../dialogDetails";
import { DIALOG_OVERLAY_CLASSES } from "../../styles/dialogSurface.classes";
export const DialogContentSurface = (props) => {
    const { actions, children, closeLabel, contentClassName, description, onClose, title } = props;
    return (_jsxs(DialogPrimitive.Portal, { children: [_jsx(DialogPrimitive.Overlay, { className: DIALOG_OVERLAY_CLASSES }), _jsxs(DialogPrimitive.Content, { className: contentClassName, children: [_jsx(DialogDetails, { description: description, title: title }), children, _jsx(DialogActions, { actions: actions }), _jsx(DialogCloseButton, { label: closeLabel, onClose: onClose })] })] }));
};
