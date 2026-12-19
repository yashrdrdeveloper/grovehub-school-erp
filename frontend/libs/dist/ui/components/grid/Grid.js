import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { GRID_BASE_CLASSES, GRID_COLUMN_CLASSES, GRID_GAP_CLASSES } from "./styles/grid.classes";
export const Grid = (props) => {
    const { children, className, columns = 2, gap = "md", ...rest } = props;
    return _jsx("div", { className: cn(GRID_BASE_CLASSES, GRID_COLUMN_CLASSES[columns], GRID_GAP_CLASSES[gap], className), ...rest, children: children });
};
