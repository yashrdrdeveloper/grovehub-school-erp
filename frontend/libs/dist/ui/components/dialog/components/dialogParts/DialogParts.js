"use client";
import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as React from "react";
import { cn } from "../../../../helpers/cn";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { Button, BUTTON_VARIANT } from "../../../button";
import { CONTROL_SIZE } from "../../../types/controlSize";
import { XIcon } from "lucide-react";
import { DIALOG_CLOSE_LABEL } from "./constants/dialog.labels";
import { DIALOG_CLOSE_BUTTON_CLASSES, DIALOG_CONTENT_CLASSES, DIALOG_DESCRIPTION_CLASSES, DIALOG_FOOTER_CLASSES, DIALOG_HEADER_CLASSES, DIALOG_OVERLAY_CLASSES, DIALOG_TITLE_CLASSES } from "./styles/dialogParts.classes";
import { DIALOG_SCREEN_READER_CLASSES } from "./styles/dialogParts.classes";
import { __ } from "../../../../../i18n/translate";
function Dialog({ ...props }) {
    return _jsx(DialogPrimitive.Root, { "data-slot": "dialog", ...props });
}
function DialogTrigger({ ...props }) {
    return _jsx(DialogPrimitive.Trigger, { "data-slot": "dialog-trigger", ...props });
}
function DialogPortal({ ...props }) {
    return _jsx(DialogPrimitive.Portal, { "data-slot": "dialog-portal", ...props });
}
function DialogClose({ ...props }) {
    return _jsx(DialogPrimitive.Close, { "data-slot": "dialog-close", ...props });
}
function DialogOverlay({ className, ...props }) {
    return (_jsx(DialogPrimitive.Overlay, { "data-slot": "dialog-overlay", className: cn(DIALOG_OVERLAY_CLASSES, className), ...props }));
}
function DialogContent({ className, children, showCloseButton = true, ...props }) {
    return (_jsxs(DialogPortal, { children: [_jsx(DialogOverlay, {}), _jsxs(DialogPrimitive.Content, { "data-slot": "dialog-content", className: cn(DIALOG_CONTENT_CLASSES, className), ...props, children: [children, showCloseButton && (_jsx(DialogPrimitive.Close, { "data-slot": "dialog-close", asChild: true, children: _jsxs(Button, { variant: BUTTON_VARIANT.GHOST, className: DIALOG_CLOSE_BUTTON_CLASSES, size: CONTROL_SIZE.SM, children: [_jsx(XIcon, {}), _jsx("span", { className: DIALOG_SCREEN_READER_CLASSES, children: __(DIALOG_CLOSE_LABEL) })] }) }))] })] }));
}
function DialogHeader({ className, ...props }) {
    return (_jsx("div", { "data-slot": "dialog-header", className: cn(DIALOG_HEADER_CLASSES, className), ...props }));
}
function DialogFooter({ className, showCloseButton = false, children, ...props }) {
    return (_jsxs("div", { "data-slot": "dialog-footer", className: cn(DIALOG_FOOTER_CLASSES, className), ...props, children: [children, showCloseButton && (_jsx(DialogPrimitive.Close, { asChild: true, children: _jsx(Button, { variant: BUTTON_VARIANT.OUTLINE, children: "Close" }) }))] }));
}
function DialogTitle({ className, ...props }) {
    return (_jsx(DialogPrimitive.Title, { "data-slot": "dialog-title", className: cn(DIALOG_TITLE_CLASSES, className), ...props }));
}
function DialogDescription({ className, ...props }) {
    return (_jsx(DialogPrimitive.Description, { "data-slot": "dialog-description", className: cn(DIALOG_DESCRIPTION_CLASSES, className), ...props }));
}
export { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogOverlay, DialogPortal, DialogTitle, DialogTrigger, };
