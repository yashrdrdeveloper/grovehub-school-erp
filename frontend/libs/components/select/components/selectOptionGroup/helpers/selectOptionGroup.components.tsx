import _map from "lodash/map";
import _partial from "lodash/partial";
import _isEqual from "lodash/isEqual";
import _some from "lodash/some";
import { SelectGroupHeading } from "../../selectGroupHeading";
import { SelectOptionItem } from "../../selectOptionItem";
import type { SelectOption } from "../../../types/select.props";
import type { SelectOptionGroupProps } from "../types/selectOptionGroup.props";
import type {
  GetSelectOptionGroupHeading,
  GetSelectOptionGroupItems,
  IsSelectedValue,
  RenderSelectOptionGroupItem,
} from "./types/selectOptionGroup.components";

export const getSelectOptionGroupItems: GetSelectOptionGroupItems = <
  TData,
  TValue,
>(
  props: SelectOptionGroupProps<TData, TValue>,
) => {
  const { group, itemRenderer, onSelect, selectedValues, type } = props;
  const { options } = group;
  const renderItem = _partial(
    renderSelectOptionGroupItem<TData, TValue>,
    itemRenderer,
    onSelect,
    selectedValues,
    type,
  );

  return _map(options, renderItem);
};

export const getSelectOptionGroupHeading: GetSelectOptionGroupHeading = (
  label,
) => {
  if (label === undefined) {
    return null;
  }

  return <SelectGroupHeading>{label}</SelectGroupHeading>;
};

const renderSelectOptionGroupItem: RenderSelectOptionGroupItem = <
  TData,
  TValue,
>(
  itemRenderer: SelectOptionGroupProps<TData, TValue>["itemRenderer"],
  onSelect: SelectOptionGroupProps<TData, TValue>["onSelect"],
  selectedValues: SelectOptionGroupProps<TData, TValue>["selectedValues"],
  type: SelectOptionGroupProps<TData, TValue>["type"],
  option: SelectOption<TValue, TData>,
) => {
  const { value } = option;
  const matchesSelectedValue = _partial(isSelectedValue, value);
  const selected = _some(selectedValues, matchesSelectedValue);
  const handleSelect = _partial(onSelect, option);

  return (
    <SelectOptionItem
      itemRenderer={itemRenderer}
      key={String(value)}
      onSelect={handleSelect}
      option={option}
      selected={selected}
      type={type}
    />
  );
};

const isSelectedValue: IsSelectedValue = (selectedValue, currentValue) => {
  return _isEqual(selectedValue, currentValue);
};
