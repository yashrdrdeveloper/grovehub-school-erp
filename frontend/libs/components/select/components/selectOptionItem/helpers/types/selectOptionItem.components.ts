import type React from "react";
import type { SelectOption } from "../../../../types/select.props";
import type { SelectOptionItemProps } from "../../types/selectOptionItem.props";

export type GetSelectOptionItemClassName = (selected: boolean) => string;

export type GetSelectOptionSelectedIndicator = (selected: boolean) => React.ReactNode;

export interface SelectOptionItemContentInput<TData, TValue> {
  option: SelectOption<TValue, TData>;
  selected: boolean;
  itemRenderer: SelectOptionItemProps<TData, TValue>["itemRenderer"];
}

export type GetSelectOptionItemContent = <TData, TValue>(
  input: SelectOptionItemContentInput<TData, TValue>,
) => React.ReactNode;
