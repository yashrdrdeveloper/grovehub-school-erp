import { useState } from "react";
import type React from "react";
import { Clock3 } from "lucide-react";
import { Button } from "../../../../../button";
import { BUTTON_VARIANT } from "../../../../../button/constants/button.variant";
import { Dropdown } from "../../../../../dropdown";
import { ICON_SIZE } from "../../../../../icon/constants/icon.size";
import { Icon } from "../../../../../icon";
import { InputBase } from "../../../inputBase";
import { InputBaseWrapper } from "../../../inputBaseWrapper";
import { CONTROL_SIZE } from "../../../../../constants/controlSize";
import { INPUT_TIME_PICKER_LABEL } from "../../../../constants/input.text";
import { getTimePickerDisplayValue } from "./helpers/timePicker.columns";
import { getTimePickerOptions } from "./helpers/timePicker.options";
import { TimePickerPanel } from "./components/timePickerPanel";
import type { TimePickerProps } from "./types/timePicker.props";

export const TimePicker: React.FC<TimePickerProps> = (props) => {
  const {
    "aria-invalid": ariaInvalid,
    className,
    clearable = false,
    copyEnabled = false,
    copyValue,
    deviceConfig,
    disabled = false,
    inputRef,
    invalid,
    max,
    min,
    onChange,
    onClear,
    onValueChange,
    prefix,
    readOnly,
    required,
    size,
    step,
    suffix,
    value,
    ...inputProps
  } = props;
  const [open, setOpen] = useState(false);
  const options = getTimePickerOptions(step, min, max);
  const label = __(INPUT_TIME_PICKER_LABEL);
  const handleOpenChange = (nextOpen: boolean): void => setOpen(nextOpen);
  const handleSelect = (nextValue: string): void => onValueChange(nextValue);
  const handleDone = (): void => setOpen(false);
  const openPicker = (): void => setOpen(true);
  const input = (
    <InputBase
      {...inputProps}
      aria-haspopup="listbox"
      aria-invalid={ariaInvalid}
      aria-label={label}
      className={deviceConfig.fieldClassName}
      disabled={disabled}
      onChange={onChange}
      readOnly={readOnly ?? true}
      ref={inputRef}
      required={required}
      type="text"
      value={getTimePickerDisplayValue(value)}
    />
  );
  const panel = (
    <TimePickerPanel
      onDone={handleDone}
      onValueChange={handleSelect}
      options={options}
      value={value}
    />
  );
  const clockAction = (
    <Button
      aria-label={label}
      disabled={disabled}
      onClick={openPicker}
      size={CONTROL_SIZE.SM}
      type="button"
      variant={BUTTON_VARIANT.GHOST}
    >
      <Icon aria-hidden="true" icon={Clock3} size={ICON_SIZE.SMALL} />
    </Button>
  );

  return (
    <InputBaseWrapper
      ariaInvalid={ariaInvalid}
      className={className}
      clearable={clearable}
      copyEnabled={copyEnabled}
      copyValue={copyValue ?? value}
      deviceConfig={deviceConfig}
      disabled={disabled}
      invalid={invalid}
      onClear={onClear}
      prefix={prefix}
      size={size}
      suffix={
        <>
          {suffix}
          {clockAction}
        </>
      }
    >
      <Dropdown
        content={panel}
        contentAlignOffset={-63}
        contentClassName="max-h-[min(70dvh,24rem)] w-[14rem] min-w-0 overflow-hidden !p-0"
        label={label}
        onOpenChange={handleOpenChange}
        open={open}
        trigger={input}
      />
    </InputBaseWrapper>
  );
};
