import type React from "react";

export const getIconAccessibilityProps = (label: string | undefined): Pick<React.SVGProps<SVGSVGElement>, "aria-hidden" | "aria-label" | "role"> => {
  if (label === undefined) {
    return { "aria-hidden": true };
  }

  return { "aria-label": label, role: "img" };
};
