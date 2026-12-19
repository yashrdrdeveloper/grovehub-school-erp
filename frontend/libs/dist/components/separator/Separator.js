import { jsx as _jsx } from "react/jsx-runtime";
import * as SeparatorPrimitive from "@radix-ui/react-separator";
import { cn } from "../../utils/cn";
import { SEPARATOR_DEFAULT_DECORATIVE, SEPARATOR_DEFAULT_ORIENTATION, } from "./constants/separator.defaults";
import { SEPARATOR_DATA_SLOT } from "./constants/separator.dataSlot";
import { SEPARATOR_BASE_CLASSES } from "./styles/separator.classes";
export const Separator = (props) => {
    const { className, decorative = SEPARATOR_DEFAULT_DECORATIVE, orientation = SEPARATOR_DEFAULT_ORIENTATION, ...rest } = props;
    return (_jsx(SeparatorPrimitive.Root, { ...rest, className: cn(SEPARATOR_BASE_CLASSES, className), "data-slot": SEPARATOR_DATA_SLOT, decorative: decorative, orientation: orientation }));
};
