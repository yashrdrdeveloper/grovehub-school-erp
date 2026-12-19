import { jsx as _jsx } from "react/jsx-runtime";
import { ChevronRight } from "lucide-react";
import { BREADCRUMB_DATA_SLOT } from "../../constants/breadcrumb.dataSlots";
import { BREADCRUMB_SEPARATOR_CLASSES } from "./styles/breadcrumbSeparator.classes";
export const BreadcrumbSeparator = (props) => {
    const { visible } = props;
    if (!visible)
        return null;
    return (_jsx(ChevronRight, { "aria-hidden": "true", className: BREADCRUMB_SEPARATOR_CLASSES, "data-slot": BREADCRUMB_DATA_SLOT.SEPARATOR }));
};
