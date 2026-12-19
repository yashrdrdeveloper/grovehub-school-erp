import type React from "react";
import _defaultTo from "lodash/defaultTo";
import { Check } from "lucide-react";
import {
  SELECT_OPTION_INDICATOR_CLASSES,
  SELECT_OPTION_ITEM_CLASSES,
  SELECT_OPTION_SELECTED_CLASSES,
} from "../styles/selectOptionItem.classes";
import { cn } from "../../../../../utils/cn";
import type { SelectItemRendererProps } from "../../../types/select.props";
import type {
  GetSelectOptionItemClassName,
  GetSelectOptionItemContent,
  GetSelectOptionSelectedIndicator,
  SelectOptionItemContentInput,
} from "./types/selectOptionItem.components";

export const getSelectOptionItemClassName: GetSelectOptionItemClassName = (
  selected,
) => {
  if (!selected) {
    return SELECT_OPTION_ITEM_CLASSES;
  }

  return cn(SELECT_OPTION_ITEM_CLASSES, SELECT_OPTION_SELECTED_CLASSES);
};

export const getSelectOptionSelectedIndicator: GetSelectOptionSelectedIndicator = (selected) => {
  return getSingleSelectIndicator(selected);
};

const getSingleSelectIndicator = (selected: boolean): React.ReactElement | null => {
  if (!selected) return null;
  return <Check aria-hidden="true" className={SELECT_OPTION_INDICATOR_CLASSES} />;
};

export const getSelectOptionItemContent: GetSelectOptionItemContent = <
  TData,
  TValue,
>(
  input: SelectOptionItemContentInput<TData, TValue>,
) => {
  const { itemRenderer: ItemRenderer, option, selected } = input;
  const { data, disabled, label, value } = option;

  if (ItemRenderer === undefined) {
    return label;
  }

  const itemRendererProps: SelectItemRendererProps<TData, TValue> = {
    option,
    data,
    value,
    label,
    selected,
    disabled: _defaultTo(disabled, false),
  };

  return <ItemRenderer {...itemRendererProps} />;
};
