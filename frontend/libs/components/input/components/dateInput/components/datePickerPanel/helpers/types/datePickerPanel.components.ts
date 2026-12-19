import type React from "react";
import type { DatePickerPanelProps } from "../../types/datePickerPanel.props";

export type GetDatePickerMonthLabel = (label: string) => React.ReactElement;

export type RenderDatePickerPreset = (
  preset: DatePickerPanelProps["presets"][number],
  onPresetSelect: DatePickerPanelProps["onPresetSelect"],
  selectedPresetId: DatePickerPanelProps["selectedPresetId"],
) => React.ReactElement;

export type GetDatePickerPresetClickHandler = (
  preset: DatePickerPanelProps["presets"][number],
  onPresetSelect: DatePickerPanelProps["onPresetSelect"],
) => () => void;

export interface GetDatePickerPresetContentInput {
  renderedPresets: React.ReactElement[];
  presetsCollapsible: boolean;
  presetListOpen: boolean;
  onPresetListToggle: DatePickerPanelProps["onPresetListToggle"];
}

export type GetDatePickerPresetContent = (
  input: GetDatePickerPresetContentInput,
) => React.ReactElement;
