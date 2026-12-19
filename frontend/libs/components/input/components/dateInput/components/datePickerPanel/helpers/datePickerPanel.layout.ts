import { INPUT_DATE_PICKER_MODE } from "../../../../../constants/input.datePickerMode";
import { DATE_PICKER_PANEL_CLASSES } from "../styles/datePickerPanel.classes";
import type { GetDatePickerPanelLayout } from "./types/datePickerPanel.layout";

export const getDatePickerPanelLayout: GetDatePickerPanelLayout = (input) => {
  const { mode, monthsVisible, presetListOpen, presetsCollapsible } = input;
  const showSecondMonth =
    mode === INPUT_DATE_PICKER_MODE.RANGE && monthsVisible === 2;
  const showPresetView = presetsCollapsible && presetListOpen;

  if (mode !== INPUT_DATE_PICKER_MODE.RANGE) {
    return {
      calendarColumns: 1,
      panelClassName: DATE_PICKER_PANEL_CLASSES,
      showPresetView,
      showSecondMonth,
    };
  }

  const mobileHeight = presetsCollapsible
    ? "h-[min(58dvh,34rem)] md:h-auto"
    : "";
  const panelClassName = `${DATE_PICKER_PANEL_CLASSES} ${mobileHeight} md:grid md:grid-cols-[10rem_minmax(0,1fr)]`;

  return {
    calendarColumns: showSecondMonth ? 2 : 1,
    panelClassName,
    showPresetView,
    showSecondMonth,
  };
};
