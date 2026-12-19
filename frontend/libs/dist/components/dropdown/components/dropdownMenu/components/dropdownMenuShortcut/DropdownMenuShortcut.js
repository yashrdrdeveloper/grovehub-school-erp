"use client";
import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_SHORTCUT_CLASSES } from "../../styles/dropdownMenu.classes";
export const DropdownMenuShortcut = (props) => {
    const { className, ...elementProps } = props;
    return _jsx("span", { "data-slot": "dropdown-menu-shortcut", className: cn(DROPDOWN_MENU_SHORTCUT_CLASSES, className), ...elementProps });
};
