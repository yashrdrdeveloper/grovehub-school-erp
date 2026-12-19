import { jsx as _jsx } from "react/jsx-runtime";
import _gt from "lodash/gt";
import _partial from "lodash/partial";
import { BREADCRUMB_FIRST_ITEM_INDEX } from "../constants/breadcrumb.index";
import { BreadcrumbItem } from "../components/breadcrumbItem/BreadcrumbItem";
export const renderBreadcrumbItemWithId = (breadcrumbId, item, index) => {
    const showSeparator = _gt(index, BREADCRUMB_FIRST_ITEM_INDEX);
    const key = `${breadcrumbId}-${index}`;
    return _jsx(BreadcrumbItem, { item: item, showSeparator: showSeparator }, key);
};
export const createBreadcrumbItemRenderer = (breadcrumbId) => {
    const renderBreadcrumbItem = _partial(renderBreadcrumbItemWithId, breadcrumbId);
    return renderBreadcrumbItem;
};
