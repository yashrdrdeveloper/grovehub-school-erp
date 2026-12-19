import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import _map from "lodash/map";
import _partial from "lodash/partial";
import { Button } from "../../../../../../../button";
import { CONTAINER_TYPE, Container } from "../../../../../../../container";
import { TEXT_AS, TEXT_SIZE, TEXT_TONE, Text } from "../../../../../../../text";
import { CONTROL_SIZE } from "../../../../../../../constants/controlSize";
import { INPUT_TIME_DONE_LABEL, INPUT_TIME_PICKER_LABEL, } from "../../../../../../constants/input.text";
import { getTimePickerColumns, getTimePickerParts, } from "../../helpers/timePicker.columns";
import { TimePickerOption } from "../timePickerOption";
import { TIME_PICKER_PANEL_CLASSES } from "./styles/timePickerPanel.classes";
export const TimePickerPanel = (props) => {
    const { onDone, onValueChange, options, value } = props;
    const parts = getTimePickerParts(value);
    const columns = getTimePickerColumns(options, parts);
    const renderColumn = _partial(renderTimePickerColumn, onValueChange);
    const renderedColumns = _map(columns, renderColumn);
    return (_jsxs(Container, { "aria-label": __(INPUT_TIME_PICKER_LABEL), className: TIME_PICKER_PANEL_CLASSES, gap: "none", type: CONTAINER_TYPE.STACK, children: [_jsx(Container, { className: "grid w-full min-w-0 grid-cols-3 gap-0 !px-0 !py-0", type: CONTAINER_TYPE.GRID, columns: 3, children: renderedColumns }), _jsx(Button, { className: "w-full rounded-none", fullWidth: true, onClick: onDone, size: CONTROL_SIZE.SM, type: "button", children: __(INPUT_TIME_DONE_LABEL) })] }));
};
const renderTimePickerColumn = (onValueChange, column) => {
    const renderOption = _partial(renderTimePickerOption, onValueChange);
    const renderedOptions = _map(column.options, renderOption);
    return (_jsxs(Container, { "aria-label": __(column.label), className: "min-w-0 gap-1 border-r border-border !px-0 last:border-r-0", role: "listbox", type: CONTAINER_TYPE.STACK, children: [_jsx(Text, { as: TEXT_AS.SPAN, className: "px-2 text-center", size: TEXT_SIZE.SMALL, tone: TEXT_TONE.MUTE, children: __(column.label) }), _jsx(Container, { className: "max-h-[min(14rem,35dvh)] min-w-0 gap-1 overflow-y-auto overscroll-contain !px-0 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden", type: CONTAINER_TYPE.STACK, children: renderedOptions })] }, column.label));
};
const renderTimePickerOption = (onValueChange, option) => {
    const onSelect = _partial(onValueChange, option.value);
    return (_jsx(TimePickerOption, { disabled: option.disabled, label: option.label, onSelect: onSelect, selected: option.selected, value: option.value }, option.label));
};
