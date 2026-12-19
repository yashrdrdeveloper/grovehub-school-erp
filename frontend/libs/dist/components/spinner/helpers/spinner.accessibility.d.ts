import type React from "react";
type SpinnerAccessibilityProps = Pick<React.HTMLAttributes<HTMLSpanElement>, "aria-hidden" | "aria-label" | "role">;
export declare const getSpinnerAccessibilityProps: (label: string | undefined) => SpinnerAccessibilityProps;
export {};
