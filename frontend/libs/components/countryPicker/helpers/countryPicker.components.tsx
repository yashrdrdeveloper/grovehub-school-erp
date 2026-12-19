import type React from "react";
import _defaultTo from "lodash/defaultTo";
import { ChevronDown } from "lucide-react";
import { Button } from "../../button";
import { BUTTON_VARIANT } from "../../button/constants/button.variant";
import { CONTROL_SIZE } from "../../constants/controlSize";
import type { CountryPickerTriggerProps } from "./types/countryPicker.components";

export const getCountryPickerTrigger = (props: CountryPickerTriggerProps): React.ReactElement => {
  const { className, currentLabel, disabled, label, trigger } = props;
  const defaultTrigger = (
    <Button
      aria-label={__(label)}
      className={className}
      disabled={disabled}
      size={CONTROL_SIZE.SM}
      suffix={<ChevronDown aria-hidden="true" className="size-3" />}
      type="button"
      variant={BUTTON_VARIANT.GHOST}
    >
      {currentLabel}
    </Button>
  );

  return _defaultTo(trigger, defaultTrigger);
};
