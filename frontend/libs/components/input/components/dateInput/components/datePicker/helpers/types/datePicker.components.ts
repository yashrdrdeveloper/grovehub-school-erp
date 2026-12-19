import type React from "react";
import type { DatePickerProps } from "../../types/datePicker.props";
import type { DatePickerPanelProps } from "../../../datePickerPanel/types/datePickerPanel.props";

export interface GetDatePickerContentInput {
  className: string;
  panelProps: DatePickerPanelProps;
}

export type GetDatePickerContent = (
  input: GetDatePickerContentInput,
) => React.ReactElement;

export interface GetDatePickerCalendarActionInput {
  label: string;
  onClick: () => void;
}

export type GetDatePickerCalendarAction = (
  input: GetDatePickerCalendarActionInput,
) => React.ReactElement;

export interface GetDatePickerInputTriggerInput {
  inputProps: Omit<
    React.ComponentProps<"input">,
    "className" | "disabled" | "readOnly" | "type" | "value"
  >;
  inputRef: DatePickerProps["inputRef"];
  label: string;
  className: string;
  disabled: boolean;
  readOnly: boolean | undefined;
  value: string;
}

export type GetDatePickerInputTrigger = (
  input: GetDatePickerInputTriggerInput,
) => React.ReactElement;

