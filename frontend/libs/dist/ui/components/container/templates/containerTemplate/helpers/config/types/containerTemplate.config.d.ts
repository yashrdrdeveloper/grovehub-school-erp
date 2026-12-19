import type { ContainerWidth } from "../../../../../constants/types/container.width";
export interface ContainerTemplateConfig {
    baseClassName: string;
    widthClassNames: Record<ContainerWidth, string>;
}
