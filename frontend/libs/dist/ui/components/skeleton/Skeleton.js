import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { SKELETON_CLASSES } from "./styles/skeleton.classes";
import { SKELETON_DATA_SLOT, SKELETON_ROLE } from "./constants/skeleton.accessibility";
export const Skeleton = (props) => {
    const { className, label, ...rest } = props;
    return _jsx("div", { "aria-hidden": label === undefined, "aria-label": label, className: cn(SKELETON_CLASSES, className), "data-slot": SKELETON_DATA_SLOT, role: SKELETON_ROLE, ...rest });
};
