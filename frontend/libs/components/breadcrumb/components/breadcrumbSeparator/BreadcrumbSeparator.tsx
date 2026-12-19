import type React from "react";
import { ChevronRight } from "lucide-react";
import { BREADCRUMB_DATA_SLOT } from "../../constants/breadcrumb.dataSlots";
import { BREADCRUMB_SEPARATOR_CLASSES } from "./styles/breadcrumbSeparator.classes";
import type { BreadcrumbSeparatorProps } from "./types/breadcrumbSeparator.props";

export const BreadcrumbSeparator: React.FC<BreadcrumbSeparatorProps> = (props) => {
  const { visible } = props;

  if (!visible) return null;

  return (
    <ChevronRight aria-hidden="true" className={BREADCRUMB_SEPARATOR_CLASSES} data-slot={BREADCRUMB_DATA_SLOT.SEPARATOR} />
  );
};
