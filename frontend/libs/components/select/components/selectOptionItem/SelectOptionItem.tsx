import type React from "react";
import { cn } from "../../../../utils/cn";
import { Button, BUTTON_VARIANT } from "../../../button";
import { Checkbox } from "../../../checkbox";
import { CHECKBOX_VARIANT } from "../../../checkbox/constants/checkbox.variant";
import { SELECT_ACCESSIBILITY_ROLE } from "../../constants/select.accessibility";
import { SELECT_TYPE } from "../../constants/select.type";
import { SELECT_OPTION_ITEM_CLASSES } from "./styles/selectOptionItem.classes";
import {
  getSelectOptionItemClassName,
  getSelectOptionItemContent,
  getSelectOptionSelectedIndicator,
} from "./helpers/selectOptionItem.components";
import type { SelectOptionItemProps } from "./types/selectOptionItem.props";

export const SelectOptionItem = <TData, TValue>(
  props: SelectOptionItemProps<TData, TValue>,
): React.JSX.Element => {
  const { itemRenderer, onSelect, option, selected, type } = props;
  const { disabled } = option;

  const className = getSelectOptionItemClassName(selected);
  const itemContent = getSelectOptionItemContent({
    itemRenderer,
    option,
    selected,
  });

  if (type === SELECT_TYPE.MULTI_SELECT) {
    return (
      <Checkbox
        aria-label={option.label}
        checked={selected}
        className={cn(SELECT_OPTION_ITEM_CLASSES, "pl-9 pr-3")}
        disabled={disabled}
        onCheckedChange={onSelect}
        variant={CHECKBOX_VARIANT.ITEM}
      >
        {itemContent}
      </Checkbox>
    );
  }

  const selectionIndicator = getSelectOptionSelectedIndicator(selected);

  return (
    <Button
      aria-selected={selected}
      className={className}
      disabled={disabled}
      fullWidth
      onClick={onSelect}
      role={SELECT_ACCESSIBILITY_ROLE.OPTION}
      suffix={selectionIndicator}
      type="button"
      variant={BUTTON_VARIANT.GHOST}
    >
      {itemContent}
    </Button>
  );
};
