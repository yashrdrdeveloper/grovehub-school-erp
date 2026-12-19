import { jsx as _jsx } from "react/jsx-runtime";
import _isUndefined from "lodash/isUndefined";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { DIALOG_DESCRIPTION_CLASSES } from "../../styles/dialogSurface.classes";
export const DialogDescriptionText = (props) => {
    const { description } = props;
    if (_isUndefined(description)) {
        return null;
    }
    return _jsx(DialogPrimitive.Description, { className: DIALOG_DESCRIPTION_CLASSES, children: description });
};
