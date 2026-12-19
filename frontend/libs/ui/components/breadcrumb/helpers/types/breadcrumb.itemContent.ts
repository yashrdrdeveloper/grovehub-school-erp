import type React from "react";
import type { BreadcrumbItem } from "../../types/breadcrumb.props";

export type GetBreadcrumbItemContent = (item: BreadcrumbItem) => React.JSX.Element;
