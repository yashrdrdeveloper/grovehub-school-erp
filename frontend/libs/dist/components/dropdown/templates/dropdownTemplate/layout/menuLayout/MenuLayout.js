import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import _map from "lodash/map";
import { DropdownMenu, DropdownMenuContent, DropdownMenuTrigger, } from "../../../../components/dropdownMenu";
import { renderAction } from "./helpers/menuLayout.components";
export const MenuLayout = (props) => {
    const { actions, content, contentAlignOffset, contentClassName, label, onOpenChange, open, trigger, } = props;
    return (_jsxs(DropdownMenu, { onOpenChange: onOpenChange, open: open, children: [_jsx(DropdownMenuTrigger, { asChild: true, children: trigger }), _jsx(DropdownMenuContent, { align: "end", alignOffset: contentAlignOffset, "aria-label": label, className: contentClassName, children: content ?? _map(actions, renderAction) })] }));
};
