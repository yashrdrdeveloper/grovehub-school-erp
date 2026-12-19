import _map from "lodash/map";
import type React from "react";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { Button } from "../../../../../button";
import { BUTTON_VARIANT } from "../../../../../button/constants/button.variant";
import { CONTAINER_TYPE, Container } from "../../../../../container";
import { Icon } from "../../../../../icon";
import { ICON_SIZE } from "../../../../../icon/constants/icon.size";
import { CONTROL_SIZE } from "../../../../../constants/controlSize";
import { getFormattedDate } from "../../../../../../utils/localization/getFormattedDate";
import {
  INPUT_DATE_APPLY_LABEL,
  INPUT_DATE_NEXT_MONTH_LABEL,
  INPUT_DATE_PREVIOUS_MONTH_LABEL,
} from "../../../../constants/input.text";
import { INPUT_DATE_PICKER_MODE } from "../../../../constants/input.datePickerMode";
import {
  getDateInputMonthOffset,
  isDateInputRangeComplete,
} from "../../../../helpers/dateInput.calendar";
import { DatePickerCalendar } from "../datePickerCalendar";
import {
  DATE_PICKER_APPLY_CLASSES,
  DATE_PICKER_CALENDAR_CONTENT_CLASSES,
  DATE_PICKER_CALENDARS_CLASSES,
  DATE_PICKER_HEADER_CLASSES,
} from "./styles/datePickerPanel.classes";
import {
  getDatePickerMonthLabel,
  getDatePickerPresetContent,
  renderDatePickerPreset,
} from "./helpers/datePickerPanel.components";
import { getDatePickerPanelLayout } from "./helpers/datePickerPanel.layout";
import type { DatePickerPanelProps } from "./types/datePickerPanel.props";

export const DatePickerPanel: React.FC<DatePickerPanelProps> = (props) => {
  const {
    maxDate,
    minDate,
    mode,
    month,
    monthsVisible,
    onApply,
    onDateSelect,
    onMonthChange,
    onPresetListToggle,
    onPresetSelect,
    presetListOpen,
    presets,
    presetsCollapsible,
    selectedPresetId,
    value,
  } = props;
  const layout = getDatePickerPanelLayout({
    mode,
    monthsVisible,
    presetListOpen,
    presetsCollapsible,
  });
  const nextMonth = getDateInputMonthOffset(month, 1);
  const previousLabel = __(INPUT_DATE_PREVIOUS_MONTH_LABEL);
  const nextLabel = __(INPUT_DATE_NEXT_MONTH_LABEL);
  const monthLabel = getFormattedDate(month, {
    month: "long",
    year: "numeric",
  });
  const nextMonthLabel = getFormattedDate(nextMonth, {
    month: "long",
    year: "numeric",
  });
  const renderedPresets = _map(presets, (preset) =>
    renderDatePickerPreset(preset, onPresetSelect, selectedPresetId),
  );
  const presetContent = getDatePickerPresetContent({
    onPresetListToggle,
    presetListOpen,
    presetsCollapsible,
    renderedPresets,
  });
  const onPreviousMonth = (): void => {
    onMonthChange(getDateInputMonthOffset(month, -1));
  };
  const onNextMonth = (): void => {
    onMonthChange(getDateInputMonthOffset(month, 1));
  };

  return (
    <Container
      className={layout.panelClassName}
      gap="none"
      type={CONTAINER_TYPE.STACK}
    >
      {mode === INPUT_DATE_PICKER_MODE.RANGE && presetContent}
      {!layout.showPresetView && (
        <Container
          className={DATE_PICKER_CALENDAR_CONTENT_CLASSES}
          gap="sm"
          type={CONTAINER_TYPE.STACK}
        >
          <Container
            align="center"
            className={DATE_PICKER_HEADER_CLASSES}
            justify="between"
            type={CONTAINER_TYPE.FLEX}
          >
            <Button
              aria-label={previousLabel}
              onClick={onPreviousMonth}
              size={CONTROL_SIZE.SM}
              type="button"
              variant={BUTTON_VARIANT.GHOST}
            >
              <Icon
                aria-hidden="true"
                icon={ChevronLeft}
                size={ICON_SIZE.SMALL}
              />
            </Button>
            {layout.showSecondMonth ? (
              <Container
                className="min-w-0 flex-1"
                columns={2}
                type={CONTAINER_TYPE.GRID}
              >
                {getDatePickerMonthLabel(monthLabel)}
                {getDatePickerMonthLabel(nextMonthLabel)}
              </Container>
            ) : (
              getDatePickerMonthLabel(monthLabel)
            )}
            <Button
              aria-label={nextLabel}
              onClick={onNextMonth}
              size={CONTROL_SIZE.SM}
              type="button"
              variant={BUTTON_VARIANT.GHOST}
            >
              <Icon
                aria-hidden="true"
                icon={ChevronRight}
                size={ICON_SIZE.SMALL}
              />
            </Button>
          </Container>
          <Container
            className={DATE_PICKER_CALENDARS_CLASSES}
            columns={layout.calendarColumns}
            type={CONTAINER_TYPE.GRID}
          >
            <DatePickerCalendar
              maxDate={maxDate}
              minDate={minDate}
              mode={mode}
              month={month}
              onDateSelect={onDateSelect}
              showMonthTitle={false}
              value={value}
            />
            {layout.showSecondMonth && (
              <DatePickerCalendar
                maxDate={maxDate}
                minDate={minDate}
                mode={mode}
                month={nextMonth}
                onDateSelect={onDateSelect}
                showMonthTitle={false}
                value={value}
              />
            )}
          </Container>
        </Container>
      )}
      {mode === INPUT_DATE_PICKER_MODE.RANGE && !layout.showPresetView && (
        <Container
          className={DATE_PICKER_APPLY_CLASSES}
          justify="end"
          type={CONTAINER_TYPE.FLEX}
        >
          <Button
            aria-label={__(INPUT_DATE_APPLY_LABEL)}
            className="h-8 w-full px-3 md:w-auto"
            disabled={!isDateInputRangeComplete(value)}
            fullWidth
            onClick={onApply}
            size={CONTROL_SIZE.SM}
            type="button"
          >
            {__(INPUT_DATE_APPLY_LABEL)}
          </Button>
        </Container>
      )}
    </Container>
  );
};
