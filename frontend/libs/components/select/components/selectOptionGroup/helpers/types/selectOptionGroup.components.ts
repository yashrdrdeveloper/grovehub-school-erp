import type React from "react";
import type { SelectOption } from "../../../../types/select.props";
import type { SelectOptionGroupProps } from "../../types/selectOptionGroup.props";

export type RenderSelectOptionGroupItem = <TData, TValue>(
  itemRenderer: SelectOptionGroupProps<TData, TValue>["itemRenderer"],
  onSelect: SelectOptionGroupProps<TData, TValue>["onSelect"],
  selectedValues: SelectOptionGroupProps<TData, TValue>["selectedValues"],
  type: SelectOptionGroupProps<TData, TValue>["type"],
  option: SelectOption<TValue, TData>,
) => React.JSX.Element;

export type GetSelectOptionGroupItems = <TData, TValue>(
  props: SelectOptionGroupProps<TData, TValue>,
) => React.ReactNode[];

export type GetSelectOptionGroupHeading = (
  label: string | undefined,
) => React.ReactNode;

export type IsSelectedValue = <TValue>(
  selectedValue: TValue,
  currentValue: TValue,
) => boolean;
