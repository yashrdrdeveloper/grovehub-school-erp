import type React from "react";
import { cn } from "../../../../../../utils/cn";
import { Dropdown } from "../../../../../dropdown";
import { InputBaseWrapper } from "../../../inputBaseWrapper";
import { INPUT_DATE_RANGE_PRESETS } from "../../../../helpers/dateRangeInput.presets";
import { useBreakpoint } from "../../../../../../hooks/useBreakpoint";
import { DatePickerFormValues } from "../datePickerFormValues";
import { DATE_PICKER_DEVICE_CONFIG } from "./deviceConfig/datePicker.deviceConfig";
import {
  getDatePickerCalendarAction,
  getDatePickerContent,
  getDatePickerInputTrigger,
} from "./helpers/datePicker.components";
import { getDatePickerPanelProps } from "./helpers/datePicker.props";
import { getDatePickerDisplayValue } from "./helpers/datePicker.displayValue";
import {
  getDatePickerCopyValue,
  getDatePickerLabel,
  getDatePickerSurfaceClassName,
} from "./helpers/datePicker.useCase";
import { useDatePickerValues } from "./hooks/useDatePickerValues";
import type { DatePickerProps } from "./types/datePicker.props";

export const DatePicker: React.FC<DatePickerProps> = (props) => {
  const {
    "aria-label": ariaLabel,
    clearable = false,
    copyEnabled = false,
    className,
    copyValue,
    deviceConfig,
    disabled = false,
    invalid,
    inputRef,
    maxDate,
    minDate,
    mode,
    name,
    onClear,
    onValueChange,
    presets = INPUT_DATE_RANGE_PRESETS,
    prefix,
    readOnly,
    size,
    suffix,
    value,
    ...inputProps
  } = props;
  const breakpoint = useBreakpoint();
  const pickerDeviceConfig = DATE_PICKER_DEVICE_CONFIG[breakpoint];
  const datePickerValues = useDatePickerValues({
    mode,
    onValueChange,
    presets,
    value,
  });
  const label = getDatePickerLabel(mode, ariaLabel);
  const displayValue = getDatePickerDisplayValue(mode, value);
  const triggerClassName = cn(
    deviceConfig.fieldClassName,
    pickerDeviceConfig.triggerClassName,
  );
  const panelProps = getDatePickerPanelProps({
    maxDate,
    minDate,
    mode,
    month: datePickerValues.month,
    deviceConfig: pickerDeviceConfig,
    values: datePickerValues,
  });
  const content = getDatePickerContent({
    className: pickerDeviceConfig.contentClassName,
    panelProps,
  });
  const handleOpenPicker = (): void => {
    datePickerValues.handleOpenChange(true);
  };
  const calendarAction = getDatePickerCalendarAction({
    label,
    onClick: handleOpenPicker,
  });
  const inputSuffix = (
    <>
      {suffix}
      {calendarAction}
    </>
  );
  const trigger = getDatePickerInputTrigger({
    className: triggerClassName,
    disabled,
    inputProps,
    inputRef,
    label,
    readOnly: readOnly ?? true,
    value: displayValue,
  });

  return (
    <>
      <DatePickerFormValues
        disabled={disabled}
        mode={mode}
        name={name}
        value={value}
      />
      <InputBaseWrapper
        className={className}
        clearable={clearable}
        copyEnabled={copyEnabled}
        copyValue={copyValue ?? getDatePickerCopyValue(mode, value)}
        deviceConfig={deviceConfig}
        disabled={disabled}
        invalid={invalid}
        onClear={onClear}
        prefix={prefix}
        size={size}
        suffix={inputSuffix}
      >
        <Dropdown
          content={content}
          contentAlignOffset={pickerDeviceConfig.contentAlignOffset}
          contentClassName={getDatePickerSurfaceClassName(
            mode,
            pickerDeviceConfig,
          )}
          label={label}
          onOpenChange={datePickerValues.handleOpenChange}
          open={datePickerValues.open}
          trigger={trigger}
        />
      </InputBaseWrapper>
    </>
  );
};
