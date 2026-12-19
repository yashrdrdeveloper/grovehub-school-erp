import type { LucideIcon } from "lucide-react";
export interface SidebarItem {
    id: string;
    label: string;
    href: string;
    icon: LucideIcon;
    current?: boolean;
}
export interface SidebarProps {
    items: readonly SidebarItem[];
    className?: string;
    collapsed?: boolean;
    label: string;
    onToggle?: () => void;
    collapseLabel?: string;
    expandLabel?: string;
}
