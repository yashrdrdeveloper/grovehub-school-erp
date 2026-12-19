import type React from "react";
import type { SelectGroup } from "../../../helpers/types/select.groups";
import type {
  SelectItemRendererProps,
  SelectOption,
} from "../../../types/select.props";
import type { SelectType } from "../../../constants/types/select.type";

export interface SelectOptionGroupProps<TData, TValue> {
  group: SelectGroup<TValue, TData>;
  selectedValues: readonly TValue[];
  onSelect: (option: SelectOption<TValue, TData>) => void;
  itemRenderer:
    React.ComponentType<SelectItemRendererProps<TData, TValue>> | undefined;
  type: SelectType;
}
