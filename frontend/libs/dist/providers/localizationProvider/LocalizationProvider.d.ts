import type React from "react";
import type { LocalizationContextValue } from "./types/localizationProvider.contextValue";
import type { LocalizationProviderProps } from "./types/localizationProvider.props";
export declare const LocalizationContext: React.Context<LocalizationContextValue | null>;
export declare const LocalizationProvider: (props: LocalizationProviderProps) => React.JSX.Element;
