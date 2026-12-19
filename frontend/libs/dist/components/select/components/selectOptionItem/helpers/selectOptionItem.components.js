import { jsx as _jsx } from "react/jsx-runtime";
import _defaultTo from "lodash/defaultTo";
import { Check } from "lucide-react";
import { SELECT_OPTION_INDICATOR_CLASSES, SELECT_OPTION_ITEM_CLASSES, SELECT_OPTION_SELECTED_CLASSES, } from "../styles/selectOptionItem.classes";
import { cn } from "../../../../../utils/cn";
export const getSelectOptionItemClassName = (selected) => {
    if (!selected) {
        return SELECT_OPTION_ITEM_CLASSES;
    }
    return cn(SELECT_OPTION_ITEM_CLASSES, SELECT_OPTION_SELECTED_CLASSES);
};
export const getSelectOptionSelectedIndicator = (selected) => {
    return getSingleSelectIndicator(selected);
};
const getSingleSelectIndicator = (selected) => {
    if (!selected)
        return null;
    return _jsx(Check, { "aria-hidden": "true", className: SELECT_OPTION_INDICATOR_CLASSES });
};
export const getSelectOptionItemContent = (input) => {
    const { itemRenderer: ItemRenderer, option, selected } = input;
    const { data, disabled, label, value } = option;
    if (ItemRenderer === undefined) {
        return label;
    }
    const itemRendererProps = {
        option,
        data,
        value,
        label,
        selected,
        disabled: _defaultTo(disabled, false),
    };
    return _jsx(ItemRenderer, { ...itemRendererProps });
};
