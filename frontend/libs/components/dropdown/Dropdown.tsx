import { useState } from "react";
import type React from "react";
import _defaultTo from "lodash/defaultTo";
import _isUndefined from "lodash/isUndefined";
import { DropdownTemplate } from "./templates/dropdownTemplate/DropdownTemplate";
import type { DropdownProps } from "./types/dropdown.props";

export const Dropdown: React.FC<DropdownProps> = (props) => {
  const {
    actions,
    content,
    contentAlignOffset,
    contentClassName,
    label,
    onOpenChange,
    open: controlledOpen,
    trigger,
  } = props;
  const [internalOpen, setInternalOpen] = useState(false);
  const open = _defaultTo(controlledOpen, internalOpen);
  const handleOpenChange = (nextOpen: boolean): void => {
    if (_isUndefined(controlledOpen)) {
      setInternalOpen(nextOpen);
    }

    if (onOpenChange !== undefined) {
      onOpenChange(nextOpen);
    }
  };

  return (
    <DropdownTemplate
      actions={_defaultTo(actions, [])}
      content={content}
      contentAlignOffset={contentAlignOffset}
      contentClassName={contentClassName}
      label={label}
      onOpenChange={handleOpenChange}
      open={open}
      trigger={trigger}
    />
  );
};
