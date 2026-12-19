import _groupBy from "lodash/groupBy";
import _keys from "lodash/keys";
import _map from "lodash/map";
import _partial from "lodash/partial";
import { SELECT_UNGROUPED_KEY } from "../constants/select.group";
import type {
  GetSelectGroupKey,
  GetSelectGroups,
  SelectGroupOption,
  SelectGroupItemRenderer,
} from "./types/select.groups";

const getSelectGroupKey: GetSelectGroupKey = (option) => {
  const { group } = option;
  return group ?? SELECT_UNGROUPED_KEY;
};

const getSelectGroupItem: SelectGroupItemRenderer = (groupedOptions, key) => {
  const groupOptions = groupedOptions[key] ?? [];

  if (key === SELECT_UNGROUPED_KEY) {
    return { options: groupOptions };
  }

  return { label: key, options: groupOptions };
};

export const getSelectGroups: GetSelectGroups = <TValue, TData>(
  options: readonly SelectGroupOption<TValue, TData>[],
) => {
  const groupedOptions = _groupBy(options, getSelectGroupKey);
  const renderGroupItem = _partial(
    getSelectGroupItem<TValue, TData>,
    groupedOptions,
  );
  const groupKeys = _keys(groupedOptions);

  return _map(groupKeys, renderGroupItem);
};
