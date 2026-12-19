import type React from "react";

type SpinnerAccessibilityProps = Pick<
  React.HTMLAttributes<HTMLSpanElement>,
  "aria-hidden" | "aria-label" | "role"
>;

export const getSpinnerAccessibilityProps = (label: string | undefined): SpinnerAccessibilityProps => {
  if (label === undefined) return { "aria-hidden": true };

  return { "aria-label": label, role: "status" };
};
