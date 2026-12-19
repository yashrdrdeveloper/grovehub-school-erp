import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { DialogContentSurface } from "./components/dialogContentSurface";
export const DialogSurface = (props) => {
    const { actions, children, closeLabel, contentClassName, description, onOpenChange, open, title, trigger } = props;
    const closeDialog = () => onOpenChange(false);
    const content = (_jsx(DialogContentSurface, { actions: actions, children: children, closeLabel: closeLabel, contentClassName: contentClassName ?? "", description: description, onClose: closeDialog, title: title }));
    if (_isUndefined(trigger)) {
        return (_jsx(DialogPrimitive.Root, { onOpenChange: onOpenChange, open: open, children: content }));
    }
    return (_jsxs(DialogPrimitive.Root, { onOpenChange: onOpenChange, open: open, children: [_jsx(DialogPrimitive.Trigger, { asChild: true, children: trigger }), content] }));
};
