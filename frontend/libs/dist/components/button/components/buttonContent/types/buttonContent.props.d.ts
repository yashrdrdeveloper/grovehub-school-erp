import type React from "react";
export interface ButtonContentProps {
    children: React.ReactNode;
    loading: boolean;
    prefix?: React.ReactNode;
    suffix?: React.ReactNode;
    labelClassName: string;
}
