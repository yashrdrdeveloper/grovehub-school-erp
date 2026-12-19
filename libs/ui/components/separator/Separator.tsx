import type React from "react";
import { Separator as SeparatorPrimitive } from "../../primitives/separator/Separator";
import type { SeparatorProps } from "../types/separator.props";

export const Separator = (props: SeparatorProps): React.JSX.Element => <SeparatorPrimitive decorative={props.decorative ?? true} orientation={props.orientation ?? "horizontal"} className={props.className} />;
