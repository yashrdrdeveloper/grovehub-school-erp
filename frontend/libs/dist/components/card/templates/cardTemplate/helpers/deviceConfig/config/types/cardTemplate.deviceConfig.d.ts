import type { CardDensity } from "../../../../../../constants/types/card.density";
export interface CardTemplateDeviceConfig {
    densityClassNames: Record<CardDensity, string>;
}
