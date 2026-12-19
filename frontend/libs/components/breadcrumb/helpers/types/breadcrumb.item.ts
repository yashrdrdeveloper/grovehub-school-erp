import type React from "react";
import type { BreadcrumbItem } from "../../types/breadcrumb.props";

export type RenderBreadcrumbItem = (item: BreadcrumbItem, index: number) => React.JSX.Element;

export type RenderBreadcrumbItemWithId = (breadcrumbId: string, item: BreadcrumbItem, index: number) => React.JSX.Element;

export type CreateBreadcrumbItemRenderer = (breadcrumbId: string) => RenderBreadcrumbItem;
