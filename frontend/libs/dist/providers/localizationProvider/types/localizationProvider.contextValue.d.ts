import type { Translate } from "../hooks/useInternationalization/types/translate";
export interface LocalizationContextValue {
    locale: string;
    timeZone?: string;
    translate: Translate;
}
