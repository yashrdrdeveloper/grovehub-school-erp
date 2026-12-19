import { jsx as _jsx } from "react/jsx-runtime";
import { DropdownMenuItem } from "../../../../../components/dropdownMenu";
import { getDropdownActionConfig } from "../../../../../helpers/dropdown.action";
export const renderAction = (action) => {
    const { disabled, id, label, onSelect } = action;
    const { menuItemClassName } = getDropdownActionConfig(action);
    return (_jsx(DropdownMenuItem, { className: menuItemClassName, disabled: disabled, onSelect: onSelect, children: label }, id));
};
