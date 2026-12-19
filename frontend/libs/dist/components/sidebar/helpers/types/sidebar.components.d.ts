import type { SidebarItem } from "../../types/sidebar.props";
import type { SidebarDeviceConfig } from "../../templates/sidebarTemplate/helpers/deviceConfig/config/types/sidebar.deviceConfig";
export interface SidebarItemsInput {
    collapsed?: boolean;
    itemClassName?: string;
    items?: readonly SidebarItem[];
}
export interface SidebarToggleInput {
    className?: string;
    collapsed?: boolean;
    collapseLabel?: string | undefined;
    deviceConfig?: SidebarDeviceConfig;
    expandLabel?: string | undefined;
    label?: string;
    onToggle?: (() => void) | undefined;
}
