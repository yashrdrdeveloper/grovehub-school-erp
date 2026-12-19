import type React from "react";
import type { SpinnerSize } from "../constants/types/spinner.size";
export interface SpinnerProps extends Omit<React.HTMLAttributes<HTMLSpanElement>, "aria-hidden" | "aria-label" | "role"> {
    label?: string;
    size?: SpinnerSize;
}
