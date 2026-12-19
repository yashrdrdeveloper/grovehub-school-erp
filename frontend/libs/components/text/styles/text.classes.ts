import { TEXT_TONE } from "../constants/text.tone";
import type { TextTone } from "../constants/types/text.tone";

export const TEXT_TONE_CLASSES: Record<TextTone, string> = {
  [TEXT_TONE.PRIMARY]: "text-foreground",
  [TEXT_TONE.SECONDARY]: "text-secondary-foreground",
  [TEXT_TONE.MUTE]: "text-muted-foreground",
};

