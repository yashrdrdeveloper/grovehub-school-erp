import type React from "react";
import { ChevronDown } from "lucide-react";
import { cn } from "../../../../utils/cn";
import {
  SELECT_ACCESSIBILITY_POPUP,
  SELECT_ACCESSIBILITY_ROLE,
} from "../../constants/select.accessibility";
import {
  SELECT_TRIGGER_CLASSES,
  SELECT_TRIGGER_ICON_CLASSES,
  SELECT_TRIGGER_ICON_OPEN_CLASSES,
} from "./styles/selectTrigger.classes";
import type { SelectTriggerProps } from "./types/selectTrigger.props";

export const SelectTrigger: React.FC<SelectTriggerProps> = (props) => {
  const {
    "aria-describedby": ariaDescribedBy,
    "aria-invalid": ariaInvalid,
    className,
    disabled = false,
    expanded,
    id,
    invalid = false,
    label,
    placeholder,
    required = false,
    value,
    ...triggerProps
  } = props;
  const isEmpty = value.length === 0;
  const accessibleName = __(label);

  return (
    <button
      {...triggerProps}
      aria-describedby={ariaDescribedBy}
      aria-expanded={expanded}
      aria-haspopup={SELECT_ACCESSIBILITY_POPUP.LISTBOX}
      aria-invalid={ariaInvalid ?? invalid}
      aria-label={accessibleName}
      aria-required={required}
      className={cn(SELECT_TRIGGER_CLASSES, className)}
      disabled={disabled}
      id={id}
      role={SELECT_ACCESSIBILITY_ROLE.COMBOBOX}
      type="button"
    >
      <span
        className={cn(
          "min-w-0 flex-1 truncate",
          isEmpty && "text-muted-foreground",
        )}
      >
        {isEmpty ? __(placeholder) : value}
      </span>
      <ChevronDown
        aria-hidden="true"
        className={cn(
          SELECT_TRIGGER_ICON_CLASSES,
          expanded && SELECT_TRIGGER_ICON_OPEN_CLASSES,
        )}
      />
    </button>
  );
};
