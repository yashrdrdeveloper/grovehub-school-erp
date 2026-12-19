import { DIALOG_SIDE } from "../../../constants/dialog.side";
import type { DialogSide } from "../../../constants/types/dialog.side";

export const DIALOG_TEMPLATE_DRAWER_TABLET_CLASSES: Record<DialogSide, string> = {
  [DIALOG_SIDE.BOTTOM]: "fixed inset-x-0 top-auto bottom-0 left-0 right-0 max-h-[90dvh] w-screen max-w-none translate-x-0 translate-y-0 rounded-t-xl rounded-b-none px-6 pt-4 pb-[max(1rem,env(safe-area-inset-bottom))] data-[state=open]:slide-in-from-bottom data-[state=closed]:slide-out-to-bottom",
  [DIALOG_SIDE.LEFT]: "fixed inset-y-0 top-0 bottom-0 left-0 right-auto h-dvh max-h-none w-[min(24rem,calc(100vw-3rem))] max-w-none translate-x-0 translate-y-0 rounded-none rounded-r-xl data-[state=open]:slide-in-from-left data-[state=closed]:slide-out-to-left",
  [DIALOG_SIDE.RIGHT]: "fixed inset-y-0 top-0 bottom-0 right-0 left-auto h-dvh max-h-none w-[min(24rem,calc(100vw-3rem))] max-w-none translate-x-0 translate-y-0 rounded-none rounded-l-xl data-[state=open]:slide-in-from-right data-[state=closed]:slide-out-to-right",
};
