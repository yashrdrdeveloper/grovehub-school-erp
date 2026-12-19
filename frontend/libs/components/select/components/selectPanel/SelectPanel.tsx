import type React from "react";
import { cn } from "../../../../utils/cn";
import { Container, CONTAINER_TYPE } from "../../../container";
import { SELECT_ACCESSIBILITY_ROLE } from "../../constants/select.accessibility";
import { SELECT_TYPE } from "../../constants/select.type";
import { SelectInfiniteScrollSentinel } from "../selectInfiniteScrollSentinel";
import { getSelectPanelComponents } from "./helpers/selectPanel.components";
import { SELECT_PANEL_CLASSES } from "./styles/selectPanel.classes";
import type { SelectPanelProps } from "./types/selectPanel.props";

export const SelectPanel = <TData, TValue>(
  props: SelectPanelProps<TData, TValue>,
): React.JSX.Element => {
  const { className, label, type } = props;
  const panelComponents = getSelectPanelComponents(props);
  const { groups, loadingRows, searchInput, statusMessage } = panelComponents;
  const { hasError, hasNext, loading, onLoadMore } = props;
  const canLoadMore = hasNext && !loading && !hasError;

  return (
    <Container
      aria-label={__(label)}
      aria-multiselectable={type === SELECT_TYPE.MULTI_SELECT}
      className={cn(SELECT_PANEL_CLASSES, className)}
      gap="sm"
      role={SELECT_ACCESSIBILITY_ROLE.LISTBOX}
      type={CONTAINER_TYPE.STACK}
    >
      {searchInput}
      {statusMessage}
      {groups}
      {loadingRows}
      <SelectInfiniteScrollSentinel enabled={canLoadMore} onLoadMore={onLoadMore} />
    </Container>
  );
};
