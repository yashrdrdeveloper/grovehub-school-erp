import type React from "react";
import _range from "lodash/range";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _size from "lodash/size";
import _gt from "lodash/gt";
import { Container, CONTAINER_TYPE } from "../../../../container";
import { Skeleton } from "../../../../skeleton";
import { TEXT_AS, TEXT_SIZE, TEXT_TONE, Text } from "../../../../text";
import {
  SELECT_EMPTY_MESSAGE,
  SELECT_ERROR_MESSAGE,
  SELECT_LOADING_MESSAGE,
} from "../../../constants/select.text";
import {
  SELECT_LOADING_SKELETON_COUNT,
  SELECT_NEXT_PAGE_SKELETON_COUNT,
} from "../../../constants/select.defaults";
import { getSelectGroups } from "../../../helpers/select.groups";
import { SelectInput } from "../../selectInput";
import { SelectOptionGroup } from "../../selectOptionGroup";
import type { SelectPanelProps } from "../types/selectPanel.props";
import type { SelectGroup } from "../../../helpers/types/select.groups";
import type {
  GetSelectPanelComponents,
  GetSelectPanelGroups,
  GetSelectPanelLoadingRows,
  GetSelectPanelSearchInput,
  GetSelectPanelStatusMessage,
  RenderSelectPanelGroup,
  RenderSelectPanelMessage,
} from "./types/selectPanel.components";
import {
  SELECT_PANEL_SEARCH_CLASSES,
  SELECT_PANEL_SKELETON_ROW_CLASSES,
} from "../styles/selectPanel.classes";

export const getSelectPanelComponents: GetSelectPanelComponents = (props) => {
  const renderedOptions = getSelectPanelGroups(props);

  return {
    searchInput: getSelectPanelSearchInput(props),
    statusMessage: getSelectPanelStatusMessage(props),
    groups: renderedOptions,
    loadingRows: getSelectPanelLoadingRows(props),
  };
};

const getSelectPanelGroups: GetSelectPanelGroups = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
) => {
  const { options } = props;
  const groups = getSelectGroups(options);
  const renderGroup = _partial(renderSelectPanelGroup<TData, TValue>, props);

  return _map(groups, renderGroup);
};

const renderSelectPanelGroup: RenderSelectPanelGroup = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
  group: SelectGroup<TValue, TData>,
  index: number,
) => {
  const { label } = group;
  const { itemRenderer, onSelect, selectedValues, type } = props;
  const key = label ?? index;

  return (
    <SelectOptionGroup
      group={group}
      itemRenderer={itemRenderer}
      key={key}
      onSelect={onSelect}
      selectedValues={selectedValues}
      type={type}
    />
  );
};

const getSelectPanelSearchInput: GetSelectPanelSearchInput = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
) => {
  const { debounceMs, onSearchChange, searchPlaceholder, showSearch } = props;

  if (!showSearch) {
    return null;
  }

  return (
    <SelectInput
      className={SELECT_PANEL_SEARCH_CLASSES}
      debounceMs={debounceMs}
      onSearchChange={onSearchChange}
      placeholder={searchPlaceholder}
    />
  );
};

const getSelectPanelStatusMessage: GetSelectPanelStatusMessage = <
  TData,
  TValue,
>(
  props: SelectPanelProps<TData, TValue>,
) => {
  const { hasError, loading, options } = props;
  const hasOptions = _gt(_size(options), 0);

  if (hasError) {
    return renderSelectPanelMessage(SELECT_ERROR_MESSAGE);
  }

  if (!hasOptions && loading) {
    return renderSelectPanelSkeletons();
  }

  if (!hasOptions) {
    return renderSelectPanelMessage(SELECT_EMPTY_MESSAGE);
  }

  return null;
};

const renderSelectPanelSkeletons = (): React.ReactNode => {
  const skeletonIndexes = _range(SELECT_LOADING_SKELETON_COUNT);
  const skeletons = _map(skeletonIndexes, renderSelectPanelSkeleton);
  return (
    <Container
      aria-label={__(SELECT_LOADING_MESSAGE)}
      className="!mx-0 w-full !px-0"
      type={CONTAINER_TYPE.STACK}
    >
      {skeletons}
    </Container>
  );
};

const renderSelectPanelSkeleton = (index: number): React.ReactElement => (
  <Container
    className={SELECT_PANEL_SKELETON_ROW_CLASSES}
    key={index}
    type={CONTAINER_TYPE.FLEX}
    align="center"
  >
    <Skeleton className="h-4 w-2/5" />
  </Container>
);

const getSelectPanelLoadingRows: GetSelectPanelLoadingRows = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
) => {
  const { hasNext, loading, options } = props;

  if (!hasNext || !loading || _size(options) === 0) {
    return null;
  }

  const skeletonIndexes = _range(SELECT_NEXT_PAGE_SKELETON_COUNT);
  const loadingRows = _map(skeletonIndexes, renderSelectPanelSkeleton);

  return (
    <Container className="!mx-0 w-full !px-0" type={CONTAINER_TYPE.STACK}>
      {loadingRows}
    </Container>
  );
};

const renderSelectPanelMessage: RenderSelectPanelMessage = (message) => {
  const translatedMessage = __(message);

  return (
    <Text as={TEXT_AS.PARAGRAPH} size={TEXT_SIZE.SMALL} tone={TEXT_TONE.MUTE}>
      {translatedMessage}
    </Text>
  );
};
