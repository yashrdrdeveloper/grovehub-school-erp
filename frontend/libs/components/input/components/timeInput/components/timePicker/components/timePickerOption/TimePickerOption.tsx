import { useEffect, useRef } from "react";
import type React from "react";
import { Button } from "../../../../../../../button";
import { BUTTON_VARIANT } from "../../../../../../../button/constants/button.variant";
import { CONTROL_SIZE } from "../../../../../../../constants/controlSize";
import { TIME_PICKER_OPTION_CLASSES } from "./styles/timePickerOption.classes";
import type { TimePickerOptionProps } from "./types/timePickerOption.props";

export const TimePickerOption: React.FC<TimePickerOptionProps> = (props) => {
  const { disabled = false, label, onSelect, selected, value } = props;
  const optionRef = useRef<HTMLButtonElement>(null);
  const handleClick = (): void => onSelect(value);

  useEffect(() => {
    if (selected) optionRef.current?.scrollIntoView({ block: "center" });
  }, [selected]);

  return (
    <Button
      aria-selected={selected}
      className={TIME_PICKER_OPTION_CLASSES}
      disabled={disabled}
      onClick={handleClick}
      ref={optionRef}
      role="option"
      size={CONTROL_SIZE.SM}
      type="button"
      variant={selected ? BUTTON_VARIANT.SECONDARY : BUTTON_VARIANT.GHOST}
    >
      {label}
    </Button>
  );
};
