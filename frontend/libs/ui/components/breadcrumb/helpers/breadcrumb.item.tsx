import _gt from "lodash/gt";
import _partial from "lodash/partial";
import { BREADCRUMB_FIRST_ITEM_INDEX } from "../constants/breadcrumb.index";
import { BreadcrumbItem } from "../components/breadcrumbItem/BreadcrumbItem";
import type { CreateBreadcrumbItemRenderer, RenderBreadcrumbItem, RenderBreadcrumbItemWithId } from "./types/breadcrumb.item";

export const renderBreadcrumbItemWithId: RenderBreadcrumbItemWithId = (breadcrumbId, item, index) => {
  const showSeparator = _gt(index, BREADCRUMB_FIRST_ITEM_INDEX);
  const key = `${breadcrumbId}-${index}`;

  return <BreadcrumbItem item={item} key={key} showSeparator={showSeparator} />;
};

export const createBreadcrumbItemRenderer: CreateBreadcrumbItemRenderer = (breadcrumbId) => {
  const renderBreadcrumbItem: RenderBreadcrumbItem = _partial(renderBreadcrumbItemWithId, breadcrumbId);
  return renderBreadcrumbItem;
};
