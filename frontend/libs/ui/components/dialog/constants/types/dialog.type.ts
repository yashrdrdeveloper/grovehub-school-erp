import type { DIALOG_TYPE } from "../dialog.type";

export type DialogType = (typeof DIALOG_TYPE)[keyof typeof DIALOG_TYPE];
