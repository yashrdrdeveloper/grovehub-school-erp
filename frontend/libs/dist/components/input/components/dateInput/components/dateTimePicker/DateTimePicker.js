import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { useState } from "react";
import { CalendarDays } from "lucide-react";
import { CONTAINER_TYPE, Container } from "../../../../../container";
import { Dropdown } from "../../../../../dropdown";
import { Icon } from "../../../../../icon";
import { ICON_SIZE } from "../../../../../icon/constants/icon.size";
import { InputBase } from "../../../inputBase";
import { INPUT_DATE_PICKER_MODE } from "../../../../constants/input.datePickerMode";
import { INPUT_DATE_TIME_PICKER_LABEL } from "../../../../constants/input.text";
import { getTimePickerOptions } from "../../../timeInput/components/timePicker/helpers/timePicker.options";
import { TimePickerPanel } from "../../../timeInput/components/timePicker/components/timePickerPanel";
import { DatePickerPanel } from "../datePickerPanel";
import { useBreakpoint } from "../../../../../../hooks/useBreakpoint";
import { DATE_PICKER_DEVICE_CONFIG } from "../datePicker/deviceConfig/datePicker.deviceConfig";
import { getDateTimePickerCalendarValue, getDateTimePickerDateValue, getDateTimePickerDisplayValue, getDateTimePickerTimeValue, getDateTimePickerTimestamp, } from "./helpers/dateTimePicker.value";
export const DateTimePicker = (props) => {
    const { "aria-label": ariaLabel, deviceConfig, disabled = false, inputRef, maxDate, minDate, name, onValueChange, readOnly, required, value, ...inputProps } = props;
    const breakpoint = useBreakpoint();
    const pickerConfig = DATE_PICKER_DEVICE_CONFIG[breakpoint];
    const [open, setOpen] = useState(false);
    const [month, setMonth] = useState(() => new Date(value ?? Date.now()));
    const dateValue = getDateTimePickerDateValue(value);
    const timeValue = getDateTimePickerTimeValue(value);
    const calendarValue = getDateTimePickerCalendarValue(dateValue);
    const label = ariaLabel ?? __(INPUT_DATE_TIME_PICKER_LABEL);
    const handleOpenChange = (nextOpen) => {
        setOpen(nextOpen);
        if (nextOpen)
            setMonth(new Date(value ?? Date.now()));
    };
    const handleDateChange = (nextDate) => {
        onValueChange(getDateTimePickerTimestamp(nextDate, timeValue));
    };
    const handleTimeChange = (nextTime) => {
        onValueChange(getDateTimePickerTimestamp(dateValue ?? getDateTimePickerDateValue(Date.now()) ?? "", nextTime));
    };
    const handleDone = () => setOpen(false);
    const panel = (_jsxs(Container, { className: "grid w-full min-w-0 grid-cols-1 gap-0 md:grid-cols-[minmax(0,1fr)_14rem]", gap: "none", type: CONTAINER_TYPE.GRID, children: [_jsx(DatePickerPanel, { maxDate: getDateTimePickerDateValue(maxDate) ?? undefined, minDate: getDateTimePickerDateValue(minDate) ?? undefined, mode: INPUT_DATE_PICKER_MODE.SINGLE, month: month, monthsVisible: 1, onApply: handleDone, onDateSelect: handleDateChange, onMonthChange: setMonth, onPresetListToggle: noop, onPresetSelect: noop, presetListOpen: false, presets: [], presetsCollapsible: false, value: calendarValue }), _jsx(TimePickerPanel, { onDone: handleDone, onValueChange: handleTimeChange, options: getTimePickerOptions(undefined, undefined, undefined), value: timeValue })] }));
    const trigger = (_jsxs("div", { className: "relative w-full", children: [_jsx(InputBase, { ...inputProps, className: `${deviceConfig.fieldClassName} cursor-pointer pr-10`, disabled: disabled, name: name, readOnly: readOnly ?? true, ref: inputRef, required: required, "aria-label": label, "aria-haspopup": "dialog", type: "text", value: getDateTimePickerDisplayValue(value) }), _jsx(Icon, { "aria-hidden": "true", className: "pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-muted-foreground", icon: CalendarDays, size: ICON_SIZE.SMALL })] }));
    return (_jsx(Dropdown, { content: panel, contentAlignOffset: pickerConfig.contentAlignOffset, contentClassName: pickerConfig.rangeSurfaceClassName, label: label, onOpenChange: handleOpenChange, open: open, trigger: trigger }));
};
const noop = () => undefined;
