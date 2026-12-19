import type React from "react";
import type { ControlSize } from "../../types/controlSize";
export interface InputProps extends Omit<React.ComponentProps<"input">, "size" | "prefix"> {
    size?: ControlSize;
    invalid?: boolean;
    prefix?: React.ReactNode;
    suffix?: React.ReactNode;
    clearable?: boolean;
    onClear?: () => void;
}
