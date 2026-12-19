import { jsx as _jsx } from "react/jsx-runtime";
import { useId } from "react";
import _map from "lodash/map";
import { createBreadcrumbItemRenderer } from "./helpers/breadcrumb.item";
import { BreadcrumbTemplate } from "./templates/breadcrumbTemplate/BreadcrumbTemplate";
export const Breadcrumb = (props) => {
    const { items, label, ...templateProps } = props;
    const breadcrumbId = useId();
    return (_jsx(BreadcrumbTemplate, { ...templateProps, label: label, children: _map(items, createBreadcrumbItemRenderer(breadcrumbId)) }));
};
