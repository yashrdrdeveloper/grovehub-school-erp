import { useCallback, useState } from "react";
import { INPUT_DATE_RANGE_PRESET } from "../../../../../../constants/input.dateRangePreset";
import { getDateInputIsoValueFromTimestamp, isDateInputRangeComplete } from "../../../../../../helpers/dateInput.calendar";
import type {
  DatePickerValues,
  UseDatePickerValues,
} from "../types/useDatePickerValues.props";
import {
  getDatePickerInitialMonth,
  getDatePickerPanelPresets,
  getDatePickerPanelValue,
  getDatePickerPresetValue,
  getNextDatePickerRangeValue,
  isDatePickerRangeMode,
} from "./helpers/datePickerValues.state";

export const useDatePickerValues: UseDatePickerValues = (input) => {
  const { mode, onValueChange, presets, value } = input;
  const [open, setOpen] = useState(false);
  const [month, setMonth] = useState(() => getDatePickerInitialMonth(value));
  const [pendingValue, setPendingValue] = useState(value);
  const [selectedPresetId, setSelectedPresetId] = useState<string>(value.presetId);
  const [presetListOpen, setPresetListOpen] = useState(false);

  const handleOpenChange = useCallback(
    (nextOpen: boolean): void => {
      setOpen(nextOpen);

      if (nextOpen) {
        setPendingValue(value);
        setMonth(getDatePickerInitialMonth(value));
        setSelectedPresetId(value.presetId);
        setPresetListOpen(false);
      }
    },
    [value],
  );

  const handleDateSelect = useCallback(
    (date: string): void => {
      if (!isDatePickerRangeMode(mode)) {
        onValueChange({ startDate: date, endDate: null, presetId: INPUT_DATE_RANGE_PRESET.CUSTOM });
        setOpen(false);
        return;
      }

      setPendingValue((currentValue) =>
        getNextDatePickerRangeValue(currentValue, date),
      );
      setSelectedPresetId(INPUT_DATE_RANGE_PRESET.CUSTOM);
    },
    [mode, onValueChange],
  );

  const handlePresetSelect = useCallback(
    (preset: (typeof presets)[number]): void => {
      const presetValue = getDatePickerPresetValue(preset);
      setSelectedPresetId(preset.id);
      setPendingValue({
        startDate: presetValue.startDate === null ? null : getDateInputIsoValueFromTimestamp(presetValue.startDate),
        endDate: presetValue.endDate === null ? null : getDateInputIsoValueFromTimestamp(presetValue.endDate),
        presetId: preset.id,
      });
      setPresetListOpen(false);
    },
    [],
  );

  const handlePresetListToggle = useCallback((): void => {
    setPresetListOpen((currentOpen) => !currentOpen);
  }, []);

  const handleApply = useCallback((): void => {
    if (!isDateInputRangeComplete(pendingValue)) {
      return;
    }

    onValueChange(pendingValue);
    setOpen(false);
  }, [onValueChange, pendingValue]);

  const handleMonthChange = useCallback((nextMonth: Date): void => {
    setMonth(nextMonth);
  }, []);

  const state: DatePickerValues = {
    open,
    month,
    panelValue: getDatePickerPanelValue(mode, value, pendingValue),
    panelPresets: getDatePickerPanelPresets(mode, presets),
    presetListOpen,
    selectedPresetId,
    handleApply,
    handleDateSelect,
    handleOpenChange,
    handlePresetListToggle,
    handlePresetSelect,
    handleMonthChange,
  };

  return state;
};
