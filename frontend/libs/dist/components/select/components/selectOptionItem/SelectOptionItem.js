import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../utils/cn";
import { Button, BUTTON_VARIANT } from "../../../button";
import { Checkbox } from "../../../checkbox";
import { CHECKBOX_VARIANT } from "../../../checkbox/constants/checkbox.variant";
import { SELECT_ACCESSIBILITY_ROLE } from "../../constants/select.accessibility";
import { SELECT_TYPE } from "../../constants/select.type";
import { SELECT_OPTION_ITEM_CLASSES } from "./styles/selectOptionItem.classes";
import { getSelectOptionItemClassName, getSelectOptionItemContent, getSelectOptionSelectedIndicator, } from "./helpers/selectOptionItem.components";
export const SelectOptionItem = (props) => {
    const { itemRenderer, onSelect, option, selected, type } = props;
    const { disabled } = option;
    const className = getSelectOptionItemClassName(selected);
    const itemContent = getSelectOptionItemContent({
        itemRenderer,
        option,
        selected,
    });
    if (type === SELECT_TYPE.MULTI_SELECT) {
        return (_jsx(Checkbox, { "aria-label": option.label, checked: selected, className: cn(SELECT_OPTION_ITEM_CLASSES, "pl-9 pr-3"), disabled: disabled, onCheckedChange: onSelect, variant: CHECKBOX_VARIANT.ITEM, children: itemContent }));
    }
    const selectionIndicator = getSelectOptionSelectedIndicator(selected);
    return (_jsx(Button, { "aria-selected": selected, className: className, disabled: disabled, fullWidth: true, onClick: onSelect, role: SELECT_ACCESSIBILITY_ROLE.OPTION, suffix: selectionIndicator, type: "button", variant: BUTTON_VARIANT.GHOST, children: itemContent }));
};
