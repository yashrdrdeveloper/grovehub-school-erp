import { jsx as _jsx } from "react/jsx-runtime";
import map from "lodash/map";
import { CONTAINER_TYPE, Container } from "../../../../../container";
import { DIALOG_SIDE, DIALOG_TYPE, Dialog } from "../../../../../dialog";
import { cn } from "../../../../../../utils/cn";
import { DROPDOWN_BOTTOM_SHEET_CONTENT_CLASSES } from "../../../../styles/dropdown.bottomSheet";
import { DropdownSheetAction } from "./components/dropdownSheetAction";
export const BottomSheetLayout = (props) => {
    const { actions, content, contentClassName, label, onOpenChange, open, trigger } = props;
    const renderAction = (action) => _jsx(DropdownSheetAction, { action: action, onClose: () => onOpenChange(false) }, action.id);
    return (_jsx(Dialog, { contentClassName: cn(DROPDOWN_BOTTOM_SHEET_CONTENT_CLASSES, contentClassName), onOpenChange: onOpenChange, open: open, side: DIALOG_SIDE.BOTTOM, title: label, trigger: trigger, type: DIALOG_TYPE.DRAWER, children: content ?? _jsx(Container, { gap: "xs", type: CONTAINER_TYPE.STACK, children: map(actions, renderAction) }) }));
};
