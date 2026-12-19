import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { cn } from "../../../../utils/cn";
import { Container, CONTAINER_TYPE } from "../../../container";
import { SELECT_ACCESSIBILITY_ROLE } from "../../constants/select.accessibility";
import { SELECT_TYPE } from "../../constants/select.type";
import { SelectInfiniteScrollSentinel } from "../selectInfiniteScrollSentinel";
import { getSelectPanelComponents } from "./helpers/selectPanel.components";
import { SELECT_PANEL_CLASSES } from "./styles/selectPanel.classes";
export const SelectPanel = (props) => {
    const { className, label, type } = props;
    const panelComponents = getSelectPanelComponents(props);
    const { groups, loadingRows, searchInput, statusMessage } = panelComponents;
    const { hasError, hasNext, loading, onLoadMore } = props;
    const canLoadMore = hasNext && !loading && !hasError;
    return (_jsxs(Container, { "aria-label": __(label), "aria-multiselectable": type === SELECT_TYPE.MULTI_SELECT, className: cn(SELECT_PANEL_CLASSES, className), gap: "sm", role: SELECT_ACCESSIBILITY_ROLE.LISTBOX, type: CONTAINER_TYPE.STACK, children: [searchInput, statusMessage, groups, loadingRows, _jsx(SelectInfiniteScrollSentinel, { enabled: canLoadMore, onLoadMore: onLoadMore })] }));
};
