import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { Check, ChevronDown, ChevronLeft } from "lucide-react";
import { Button } from "../../../../../../button";
import { BUTTON_VARIANT } from "../../../../../../button/constants/button.variant";
import { CONTAINER_TYPE, Container } from "../../../../../../container";
import { Text } from "../../../../../../text";
import { TEXT_AS } from "../../../../../../text/constants/text.as";
import { TEXT_SIZE } from "../../../../../../text/constants/text.size";
import { TEXT_TONE } from "../../../../../../text/constants/text.tone";
import { CONTROL_SIZE } from "../../../../../../constants/controlSize";
import { INPUT_DATE_BACK_TO_CALENDAR_LABEL, INPUT_DATE_CHOOSE_PRESET_LABEL, INPUT_DATE_PRESET_LABEL, } from "../../../../../constants/input.text";
import { DATE_PICKER_PRESET_BUTTON_CLASSES, DATE_PICKER_PRESETS_CLASSES, } from "../styles/datePickerPanel.classes";
const getPresetClickHandler = (preset, onPresetSelect) => {
    return () => onPresetSelect(preset);
};
export const getDatePickerMonthLabel = (label) => {
    return (_jsx(Text, { as: TEXT_AS.SPAN, className: "min-w-0 text-center", size: TEXT_SIZE.MEDIUM, tone: TEXT_TONE.PRIMARY, children: label }));
};
export const renderDatePickerPreset = (preset, onPresetSelect, selectedPresetId) => {
    const selected = selectedPresetId === preset.id;
    return (_jsx(Button, { "aria-pressed": selected, className: DATE_PICKER_PRESET_BUTTON_CLASSES, "data-selected": selected, onClick: getPresetClickHandler(preset, onPresetSelect), size: CONTROL_SIZE.SM, suffix: selected ? _jsx(Check, { "aria-hidden": "true", className: "size-4 shrink-0" }) : undefined, type: "button", variant: BUTTON_VARIANT.GHOST, children: __(preset.label) }, preset.id));
};
export const getDatePickerPresetContent = (input) => {
    const { onPresetListToggle, presetListOpen, presetsCollapsible, renderedPresets, } = input;
    if (!presetsCollapsible) {
        return (_jsx(Container, { "aria-label": __(INPUT_DATE_PRESET_LABEL), className: DATE_PICKER_PRESETS_CLASSES, type: CONTAINER_TYPE.FLEX, children: renderedPresets }));
    }
    if (presetListOpen) {
        return (_jsxs(Container, { className: "flex min-h-0 w-full flex-1 flex-col gap-2 !px-0", type: CONTAINER_TYPE.STACK, children: [_jsx(Button, { className: "w-full justify-start", onClick: onPresetListToggle, prefix: _jsx(ChevronLeft, { "aria-hidden": "true", className: "size-4 shrink-0" }), size: CONTROL_SIZE.MD, type: "button", variant: BUTTON_VARIANT.GHOST, children: __(INPUT_DATE_BACK_TO_CALENDAR_LABEL) }), _jsx(Container, { "aria-label": __(INPUT_DATE_PRESET_LABEL), className: `${DATE_PICKER_PRESETS_CLASSES} min-h-0 max-h-none flex-1`, type: CONTAINER_TYPE.FLEX, children: renderedPresets })] }));
    }
    return (_jsx(Container, { className: "w-full min-w-0 gap-2 px-0", type: CONTAINER_TYPE.STACK, children: _jsx(Button, { "aria-expanded": presetListOpen, className: "w-full justify-between", onClick: onPresetListToggle, size: CONTROL_SIZE.MD, suffix: _jsx(ChevronDown, { "aria-hidden": "true", className: "size-4 shrink-0" }), type: "button", variant: BUTTON_VARIANT.OUTLINE, children: __(INPUT_DATE_CHOOSE_PRESET_LABEL) }) }));
};
