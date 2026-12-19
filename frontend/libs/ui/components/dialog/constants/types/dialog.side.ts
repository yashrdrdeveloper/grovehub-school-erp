import type { DIALOG_SIDE } from "../dialog.side";

export type DialogSide = (typeof DIALOG_SIDE)[keyof typeof DIALOG_SIDE];
