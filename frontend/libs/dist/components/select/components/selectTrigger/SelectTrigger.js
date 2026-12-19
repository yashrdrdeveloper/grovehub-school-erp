import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { ChevronDown } from "lucide-react";
import { cn } from "../../../../utils/cn";
import { SELECT_ACCESSIBILITY_POPUP, SELECT_ACCESSIBILITY_ROLE, } from "../../constants/select.accessibility";
import { SELECT_TRIGGER_CLASSES, SELECT_TRIGGER_ICON_CLASSES, SELECT_TRIGGER_ICON_OPEN_CLASSES, } from "./styles/selectTrigger.classes";
export const SelectTrigger = (props) => {
    const { "aria-describedby": ariaDescribedBy, "aria-invalid": ariaInvalid, className, disabled = false, expanded, id, invalid = false, label, placeholder, required = false, value, ...triggerProps } = props;
    const isEmpty = value.length === 0;
    const accessibleName = __(label);
    return (_jsxs("button", { ...triggerProps, "aria-describedby": ariaDescribedBy, "aria-expanded": expanded, "aria-haspopup": SELECT_ACCESSIBILITY_POPUP.LISTBOX, "aria-invalid": ariaInvalid ?? invalid, "aria-label": accessibleName, "aria-required": required, className: cn(SELECT_TRIGGER_CLASSES, className), disabled: disabled, id: id, role: SELECT_ACCESSIBILITY_ROLE.COMBOBOX, type: "button", children: [_jsx("span", { className: cn("min-w-0 flex-1 truncate", isEmpty && "text-muted-foreground"), children: isEmpty ? __(placeholder) : value }), _jsx(ChevronDown, { "aria-hidden": "true", className: cn(SELECT_TRIGGER_ICON_CLASSES, expanded && SELECT_TRIGGER_ICON_OPEN_CLASSES) })] }));
};
