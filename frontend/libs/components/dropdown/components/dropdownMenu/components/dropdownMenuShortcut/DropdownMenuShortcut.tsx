"use client";

import type React from "react";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_MENU_SHORTCUT_CLASSES } from "../../styles/dropdownMenu.classes";
import type { DropdownMenuShortcutProps } from "./types/dropdownMenuShortcut.props";

export const DropdownMenuShortcut = (props: DropdownMenuShortcutProps): React.JSX.Element => {
  const { className, ...elementProps } = props;
  return <span data-slot="dropdown-menu-shortcut" className={cn(DROPDOWN_MENU_SHORTCUT_CLASSES, className)} {...elementProps} />;
};
