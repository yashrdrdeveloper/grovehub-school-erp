import type React from "react";
import { BREADCRUMB_DATA_SLOT } from "../../constants/breadcrumb.dataSlots";
import { BREADCRUMB_ITEM_CLASSES } from "./styles/breadcrumbItem.classes";
import { getBreadcrumbItemContent } from "../../helpers/breadcrumb.itemContent";
import { BreadcrumbSeparator } from "../breadcrumbSeparator/BreadcrumbSeparator";
import type { BreadcrumbItemProps } from "./types/breadcrumbItem.props";

export const BreadcrumbItem: React.FC<BreadcrumbItemProps> = (props) => {
  const { item, showSeparator } = props;
  const itemContent = getBreadcrumbItemContent(item);

  return (
    <li className={BREADCRUMB_ITEM_CLASSES} data-slot={BREADCRUMB_DATA_SLOT.ITEM}>
      <BreadcrumbSeparator visible={showSeparator} />
      {itemContent}
    </li>
  );
};
