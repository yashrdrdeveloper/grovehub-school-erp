import type React from "react";
import { useId } from "react";
import _map from "lodash/map";

import { createBreadcrumbItemRenderer } from "./helpers/breadcrumb.item";
import { BreadcrumbTemplate } from "./templates/breadcrumbTemplate/BreadcrumbTemplate";
import type { BreadcrumbProps } from "./types/breadcrumb.props";

export const Breadcrumb: React.FC<BreadcrumbProps> = (props) => {
  const { items, label, ...templateProps } = props;
  const breadcrumbId = useId();

  return (
    <BreadcrumbTemplate {...templateProps} label={label}>
      {_map(items, createBreadcrumbItemRenderer(breadcrumbId))}
    </BreadcrumbTemplate>
  );
};
