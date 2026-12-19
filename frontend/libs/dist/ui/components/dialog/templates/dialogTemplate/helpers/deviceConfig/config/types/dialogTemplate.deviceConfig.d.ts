import type { DialogSide } from "../../../../../../constants/types/dialog.side";
export interface DialogTemplateDeviceConfig {
    modalClassName: string;
    drawerClassNames: Record<DialogSide, string>;
}
