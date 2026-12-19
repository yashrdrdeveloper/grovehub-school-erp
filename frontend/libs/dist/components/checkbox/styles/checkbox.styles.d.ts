export declare const CHECKBOX_STYLES: (props?: ({
    variant?: "default" | "item" | null | undefined;
} & import("class-variance-authority/types").ClassProp) | undefined) => string;
export declare const CHECKBOX_INDICATOR_CLASSES = "inline-flex shrink-0 items-center justify-center";
export declare const CHECKBOX_ITEM_INDICATOR_CLASSES = "absolute left-3 top-1/2 inline-flex size-[18px] -translate-y-1/2 items-center justify-center text-primary-foreground";
export declare const CHECKBOX_ITEM_BOX_CLASSES = "pointer-events-none absolute left-3 top-1/2 size-[18px] -translate-y-1/2 rounded-[2px] border-2 border-muted-foreground/70 bg-background transition-colors group-data-[state=checked]/checkbox:border-primary group-data-[state=checked]/checkbox:bg-primary";
export declare const CHECKBOX_INDICATOR_CLASS_BY_VARIANT: {
    readonly default: "inline-flex shrink-0 items-center justify-center";
    readonly item: "absolute left-3 top-1/2 inline-flex size-[18px] -translate-y-1/2 items-center justify-center text-primary-foreground";
};
