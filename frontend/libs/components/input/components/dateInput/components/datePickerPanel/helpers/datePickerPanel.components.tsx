import { Check, ChevronDown, ChevronLeft } from "lucide-react";
import { Button } from "../../../../../../button";
import { BUTTON_VARIANT } from "../../../../../../button/constants/button.variant";
import { CONTAINER_TYPE, Container } from "../../../../../../container";
import { Text } from "../../../../../../text";
import { TEXT_AS } from "../../../../../../text/constants/text.as";
import { TEXT_SIZE } from "../../../../../../text/constants/text.size";
import { TEXT_TONE } from "../../../../../../text/constants/text.tone";
import { CONTROL_SIZE } from "../../../../../../constants/controlSize";
import {
  INPUT_DATE_BACK_TO_CALENDAR_LABEL,
  INPUT_DATE_CHOOSE_PRESET_LABEL,
  INPUT_DATE_PRESET_LABEL,
} from "../../../../../constants/input.text";
import {
  DATE_PICKER_PRESET_BUTTON_CLASSES,
  DATE_PICKER_PRESETS_CLASSES,
} from "../styles/datePickerPanel.classes";
import type {
  GetDatePickerMonthLabel,
  GetDatePickerPresetClickHandler,
  GetDatePickerPresetContent,
  RenderDatePickerPreset,
} from "./types/datePickerPanel.components";

const getPresetClickHandler: GetDatePickerPresetClickHandler = (
  preset,
  onPresetSelect,
) => {
  return () => onPresetSelect(preset);
};

export const getDatePickerMonthLabel: GetDatePickerMonthLabel = (label) => {
  return (
    <Text
      as={TEXT_AS.SPAN}
      className="min-w-0 text-center"
      size={TEXT_SIZE.MEDIUM}
      tone={TEXT_TONE.PRIMARY}
    >
      {label}
    </Text>
  );
};

export const renderDatePickerPreset: RenderDatePickerPreset = (
  preset,
  onPresetSelect,
  selectedPresetId,
) => {
  const selected = selectedPresetId === preset.id;

  return (
    <Button
      aria-pressed={selected}
      className={DATE_PICKER_PRESET_BUTTON_CLASSES}
      data-selected={selected}
      key={preset.id}
      onClick={getPresetClickHandler(preset, onPresetSelect)}
      size={CONTROL_SIZE.SM}
      suffix={selected ? <Check aria-hidden="true" className="size-4 shrink-0" /> : undefined}
      type="button"
      variant={BUTTON_VARIANT.GHOST}
    >
      {__(preset.label)}
    </Button>
  );
};

export const getDatePickerPresetContent: GetDatePickerPresetContent = (
  input,
) => {
  const {
    onPresetListToggle,
    presetListOpen,
    presetsCollapsible,
    renderedPresets,
  } = input;

  if (!presetsCollapsible) {
    return (
      <Container
        aria-label={__(INPUT_DATE_PRESET_LABEL)}
        className={DATE_PICKER_PRESETS_CLASSES}
        type={CONTAINER_TYPE.FLEX}
      >
        {renderedPresets}
      </Container>
    );
  }

  if (presetListOpen) {
    return (
      <Container
        className="flex min-h-0 w-full flex-1 flex-col gap-2 !px-0"
        type={CONTAINER_TYPE.STACK}
      >
        <Button
          className="w-full justify-start"
          onClick={onPresetListToggle}
          prefix={<ChevronLeft aria-hidden="true" className="size-4 shrink-0" />}
          size={CONTROL_SIZE.MD}
          type="button"
          variant={BUTTON_VARIANT.GHOST}
        >
          {__(INPUT_DATE_BACK_TO_CALENDAR_LABEL)}
        </Button>
        <Container
          aria-label={__(INPUT_DATE_PRESET_LABEL)}
          className={`${DATE_PICKER_PRESETS_CLASSES} min-h-0 max-h-none flex-1`}
          type={CONTAINER_TYPE.FLEX}
        >
          {renderedPresets}
        </Container>
      </Container>
    );
  }

  return (
    <Container
      className="w-full min-w-0 gap-2 px-0"
      type={CONTAINER_TYPE.STACK}
    >
      <Button
        aria-expanded={presetListOpen}
        className="w-full justify-between"
        onClick={onPresetListToggle}
        size={CONTROL_SIZE.MD}
        suffix={<ChevronDown aria-hidden="true" className="size-4 shrink-0" />}
        type="button"
        variant={BUTTON_VARIANT.OUTLINE}
      >
        {__(INPUT_DATE_CHOOSE_PRESET_LABEL)}
      </Button>
    </Container>
  );
};
