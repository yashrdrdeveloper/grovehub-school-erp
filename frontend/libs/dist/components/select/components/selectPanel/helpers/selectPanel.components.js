import { jsx as _jsx } from "react/jsx-runtime";
import _range from "lodash/range";
import _map from "lodash/map";
import _partial from "lodash/partial";
import _size from "lodash/size";
import _gt from "lodash/gt";
import { Container, CONTAINER_TYPE } from "../../../../container";
import { Skeleton } from "../../../../skeleton";
import { TEXT_AS, TEXT_SIZE, TEXT_TONE, Text } from "../../../../text";
import { SELECT_EMPTY_MESSAGE, SELECT_ERROR_MESSAGE, SELECT_LOADING_MESSAGE, } from "../../../constants/select.text";
import { SELECT_LOADING_SKELETON_COUNT, SELECT_NEXT_PAGE_SKELETON_COUNT, } from "../../../constants/select.defaults";
import { getSelectGroups } from "../../../helpers/select.groups";
import { SelectInput } from "../../selectInput";
import { SelectOptionGroup } from "../../selectOptionGroup";
import { SELECT_PANEL_SEARCH_CLASSES, SELECT_PANEL_SKELETON_ROW_CLASSES, } from "../styles/selectPanel.classes";
export const getSelectPanelComponents = (props) => {
    const renderedOptions = getSelectPanelGroups(props);
    return {
        searchInput: getSelectPanelSearchInput(props),
        statusMessage: getSelectPanelStatusMessage(props),
        groups: renderedOptions,
        loadingRows: getSelectPanelLoadingRows(props),
    };
};
const getSelectPanelGroups = (props) => {
    const { options } = props;
    const groups = getSelectGroups(options);
    const renderGroup = _partial((renderSelectPanelGroup), props);
    return _map(groups, renderGroup);
};
const renderSelectPanelGroup = (props, group, index) => {
    const { label } = group;
    const { itemRenderer, onSelect, selectedValues, type } = props;
    const key = label ?? index;
    return (_jsx(SelectOptionGroup, { group: group, itemRenderer: itemRenderer, onSelect: onSelect, selectedValues: selectedValues, type: type }, key));
};
const getSelectPanelSearchInput = (props) => {
    const { debounceMs, onSearchChange, searchPlaceholder, showSearch } = props;
    if (!showSearch) {
        return null;
    }
    return (_jsx(SelectInput, { className: SELECT_PANEL_SEARCH_CLASSES, debounceMs: debounceMs, onSearchChange: onSearchChange, placeholder: searchPlaceholder }));
};
const getSelectPanelStatusMessage = (props) => {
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
const renderSelectPanelSkeletons = () => {
    const skeletonIndexes = _range(SELECT_LOADING_SKELETON_COUNT);
    const skeletons = _map(skeletonIndexes, renderSelectPanelSkeleton);
    return (_jsx(Container, { "aria-label": __(SELECT_LOADING_MESSAGE), className: "!mx-0 w-full !px-0", type: CONTAINER_TYPE.STACK, children: skeletons }));
};
const renderSelectPanelSkeleton = (index) => (_jsx(Container, { className: SELECT_PANEL_SKELETON_ROW_CLASSES, type: CONTAINER_TYPE.FLEX, align: "center", children: _jsx(Skeleton, { className: "h-4 w-2/5" }) }, index));
const getSelectPanelLoadingRows = (props) => {
    const { hasNext, loading, options } = props;
    if (!hasNext || !loading || _size(options) === 0) {
        return null;
    }
    const skeletonIndexes = _range(SELECT_NEXT_PAGE_SKELETON_COUNT);
    const loadingRows = _map(skeletonIndexes, renderSelectPanelSkeleton);
    return (_jsx(Container, { className: "!mx-0 w-full !px-0", type: CONTAINER_TYPE.STACK, children: loadingRows }));
};
const renderSelectPanelMessage = (message) => {
    const translatedMessage = __(message);
    return (_jsx(Text, { as: TEXT_AS.PARAGRAPH, size: TEXT_SIZE.SMALL, tone: TEXT_TONE.MUTE, children: translatedMessage }));
};
