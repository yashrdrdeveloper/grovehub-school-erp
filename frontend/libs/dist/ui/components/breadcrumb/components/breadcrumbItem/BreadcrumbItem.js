import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { BREADCRUMB_DATA_SLOT } from "../../constants/breadcrumb.dataSlots";
import { BREADCRUMB_ITEM_CLASSES } from "./styles/breadcrumbItem.classes";
import { getBreadcrumbItemContent } from "../../helpers/breadcrumb.itemContent";
import { BreadcrumbSeparator } from "../breadcrumbSeparator/BreadcrumbSeparator";
export const BreadcrumbItem = (props) => {
    const { item, showSeparator } = props;
    const itemContent = getBreadcrumbItemContent(item);
    return (_jsxs("li", { className: BREADCRUMB_ITEM_CLASSES, "data-slot": BREADCRUMB_DATA_SLOT.ITEM, children: [_jsx(BreadcrumbSeparator, { visible: showSeparator }), itemContent] }));
};
