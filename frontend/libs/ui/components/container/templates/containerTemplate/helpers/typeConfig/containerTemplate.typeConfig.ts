import type React from "react";
import _get from "lodash/get";
import _omit from "lodash/omit";
import { cn } from "../../../../../../helpers/cn";
import { CONTAINER_TYPE } from "../../../../constants/container.type";
import type { ContainerType } from "../../../../constants/types/container.type";
import { CONTAINER_TEMPLATE_DEFAULT_TYPE_KEY } from "./constants/containerTemplate.defaultTypeKey";
import { CONTAINER_TEMPLATE_LAYOUT_PROP_NAMES } from "./constants/containerTemplate.layoutPropNames";
import { getContainerTemplateDefaultConfig } from "./config/containerTemplate.default";
import { getContainerFlexConfig } from "./config/containerTemplate.flex";
import { getContainerGridConfig } from "./config/containerTemplate.grid";
import { getContainerSectionConfig } from "./config/containerTemplate.section";
import { getContainerStackConfig } from "./config/containerTemplate.stack";
import type { GetContainerTemplateTypeDefinition } from "./config/types/containerTemplate.typeDefinition";
import type { ContainerTemplateTypeConfig, GetContainerTemplateTypeConfig } from "./types/containerTemplate.typeConfig";

const CONTAINER_TEMPLATE_TYPE_CONFIG_GETTERS: Record<ContainerType, GetContainerTemplateTypeDefinition> = {
  [CONTAINER_TYPE.FLEX]: getContainerFlexConfig,
  [CONTAINER_TYPE.GRID]: getContainerGridConfig,
  [CONTAINER_TYPE.STACK]: getContainerStackConfig,
  [CONTAINER_TYPE.SECTION]: getContainerSectionConfig,
};

const CONTAINER_TEMPLATE_TYPE_CONFIG_GETTERS_BY_KEY: Record<
  ContainerType | typeof CONTAINER_TEMPLATE_DEFAULT_TYPE_KEY,
  GetContainerTemplateTypeDefinition
> = {
  [CONTAINER_TEMPLATE_DEFAULT_TYPE_KEY]: getContainerTemplateDefaultConfig,
  ...CONTAINER_TEMPLATE_TYPE_CONFIG_GETTERS,
};

export const getContainerTemplateTypeConfig: GetContainerTemplateTypeConfig = (props, baseClassNames) => {
  const { className, type } = props;
  const rendererProps = _omit(props, CONTAINER_TEMPLATE_LAYOUT_PROP_NAMES);
  const typeKey = type ?? CONTAINER_TEMPLATE_DEFAULT_TYPE_KEY;
  
  const getTypeConfig = _get(
    CONTAINER_TEMPLATE_TYPE_CONFIG_GETTERS_BY_KEY,
    typeKey,
    getContainerTemplateDefaultConfig,
  );

  const typeConfig = getTypeConfig(props);
  const classNames = [...baseClassNames, ...typeConfig.classNames, className];

  const resolvedRendererProps: React.HTMLAttributes<HTMLElement> = {
    ...rendererProps,
    ...typeConfig.rendererProps,
    className: cn(...classNames),
  };

  const config: ContainerTemplateTypeConfig = {
    renderer: typeConfig.renderer,
    rendererProps: resolvedRendererProps,
  };

  return config;
};
