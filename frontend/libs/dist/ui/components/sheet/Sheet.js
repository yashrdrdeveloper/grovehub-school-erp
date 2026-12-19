import { jsx as _jsx } from "react/jsx-runtime";
import { Dialog } from "../dialog/Dialog";
import { SHEET_SIDE_CLASSES } from "./styles/sheet.sideClasses";
export const Sheet = (props) => {
    const { side = "bottom", ...dialogProps } = props;
    const contentClassName = SHEET_SIDE_CLASSES[side];
    return _jsx(Dialog, { ...dialogProps, contentClassName: contentClassName });
};
