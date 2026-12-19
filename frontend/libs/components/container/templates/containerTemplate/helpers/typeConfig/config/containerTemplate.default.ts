import type { ContainerTemplateTypeDefinition } from "./types/containerTemplate.typeDefinition";

export const getContainerTemplateDefaultConfig = (): ContainerTemplateTypeDefinition => ({
  renderer: "div",
  classNames: [],
  rendererProps: {},
});
