import type React from "react";
import type {
  SelectItemRendererProps,
  SelectOption,
} from "../../../types/select.props";
import type { SelectType } from "../../../constants/types/select.type";

export interface SelectOptionItemProps<TData, TValue> {
  option: SelectOption<TValue, TData>;
  selected: boolean;
  type: SelectType;
  onSelect: () => void;
  itemRenderer:
    React.ComponentType<SelectItemRendererProps<TData, TValue>> | undefined;
}
