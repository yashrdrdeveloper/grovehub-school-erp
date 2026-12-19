import type React from "react";
import type { TextAs } from "../constants/types/text.as";
import type { TextSize } from "../constants/types/text.size";
import type { TextTone } from "../constants/types/text.tone";
export interface TextProps extends React.HTMLAttributes<HTMLElement> {
    children?: React.ReactNode;
    as?: TextAs;
    size?: TextSize;
    tone?: TextTone;
}
