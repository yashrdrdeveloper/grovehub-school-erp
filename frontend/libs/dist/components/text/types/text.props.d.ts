import type React from "react";
import type { TextAs } from "../constants/types/text.as";
import type { TextSize } from "../constants/types/text.size";
import type { TextTone } from "../constants/types/text.tone";
export type TextElementProps = React.HTMLAttributes<HTMLElement> & {
    htmlFor?: string;
};
export interface TextProps extends TextElementProps {
    children?: React.ReactNode;
    as?: TextAs;
    size?: TextSize;
    tone?: TextTone;
}
