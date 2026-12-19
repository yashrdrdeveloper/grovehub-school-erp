import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { Dialog as DialogPrimitive, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "./components/dialogParts/DialogParts";
const DialogDetails = (props) => {
    const { description, title } = props;
    const content = [];
    content.push(_jsx(DialogTitle, { children: title }, "title"));
    if (description)
        content.push(_jsx(DialogDescription, { children: description }, "description"));
    return _jsx(DialogHeader, { children: content });
};
const DialogActions = (props) => {
    const { actions } = props;
    if (actions === undefined || actions === null || actions === false)
        return null;
    return _jsx(DialogFooter, { children: actions });
};
const DialogBody = (props) => {
    const { actions, children, contentClassName, description, title } = props;
    const contentProps = {};
    if (contentClassName !== undefined)
        contentProps.className = contentClassName;
    const detailsProps = { title };
    if (description !== undefined)
        detailsProps.description = description;
    return _jsxs(DialogContent, { ...contentProps, children: [_jsx(DialogDetails, { ...detailsProps }), children, _jsx(DialogActions, { actions: actions })] });
};
export const Dialog = (props) => {
    const { actions, children, contentClassName, description, onOpenChange, open, title, trigger } = props;
    const bodyProps = { children, onOpenChange, open, title };
    if (actions !== undefined)
        bodyProps.actions = actions;
    if (description !== undefined)
        bodyProps.description = description;
    if (contentClassName !== undefined)
        bodyProps.contentClassName = contentClassName;
    const dialogBody = _jsx(DialogBody, { ...bodyProps, children: children });
    if (trigger)
        return _jsxs(DialogPrimitive, { onOpenChange: onOpenChange, open: open, children: [_jsx(DialogTrigger, { asChild: true, children: trigger }), dialogBody] });
    return _jsx(DialogPrimitive, { onOpenChange: onOpenChange, open: open, children: dialogBody });
};
