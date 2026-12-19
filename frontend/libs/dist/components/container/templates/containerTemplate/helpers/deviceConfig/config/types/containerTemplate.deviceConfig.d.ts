import type { ContainerWidth } from "../../../../../../constants/types/container.width";
export interface ContainerTemplateDeviceConfig {
    baseClassName: string;
    widthClassNames: Record<ContainerWidth, string>;
}
