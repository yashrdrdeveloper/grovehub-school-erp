import type { TEXT_AS } from "../text.as";

export type TextAs = (typeof TEXT_AS)[keyof typeof TEXT_AS];
