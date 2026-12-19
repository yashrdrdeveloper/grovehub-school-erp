import { jsx as _jsx } from "react/jsx-runtime";
import { useBreakpoint } from "../../../hooks/useBreakpoint/useBreakpoint";
import { Dialog } from "../dialog/Dialog";
import { Sheet } from "../sheet/Sheet";
import { BREAKPOINT_TYPE } from "../../../hooks/constants/breakpoint.type";
export const ResponsiveDialog = (props) => {
    const breakpoint = useBreakpoint();
    if (breakpoint === BREAKPOINT_TYPE.MOBILE || breakpoint === BREAKPOINT_TYPE.TABLET)
        return _jsx(Sheet, { ...props });
    return _jsx(Dialog, { ...props });
};
