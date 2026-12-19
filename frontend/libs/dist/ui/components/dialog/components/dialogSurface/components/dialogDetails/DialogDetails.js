import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { DialogDescriptionText } from "../dialogDescriptionText";
import { DIALOG_HEADER_CLASSES, DIALOG_TITLE_CLASSES } from "../../styles/dialogSurface.classes";
export const DialogDetails = (props) => {
    const { description, title } = props;
    return (_jsxs("div", { className: DIALOG_HEADER_CLASSES, children: [_jsx(DialogPrimitive.Title, { className: DIALOG_TITLE_CLASSES, children: title }), _jsx(DialogDescriptionText, { description: description })] }));
};
