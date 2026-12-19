import { jsx as _jsx } from "react/jsx-runtime";
import { useState } from "react";
import _defaultTo from "lodash/defaultTo";
import _isUndefined from "lodash/isUndefined";
import { DropdownTemplate } from "./templates/dropdownTemplate/DropdownTemplate";
export const Dropdown = (props) => {
    const { actions, content, contentAlignOffset, contentClassName, label, onOpenChange, open: controlledOpen, trigger, } = props;
    const [internalOpen, setInternalOpen] = useState(false);
    const open = _defaultTo(controlledOpen, internalOpen);
    const handleOpenChange = (nextOpen) => {
        if (_isUndefined(controlledOpen)) {
            setInternalOpen(nextOpen);
        }
        if (onOpenChange !== undefined) {
            onOpenChange(nextOpen);
        }
    };
    return (_jsx(DropdownTemplate, { actions: _defaultTo(actions, []), content: content, contentAlignOffset: contentAlignOffset, contentClassName: contentClassName, label: label, onOpenChange: handleOpenChange, open: open, trigger: trigger }));
};
