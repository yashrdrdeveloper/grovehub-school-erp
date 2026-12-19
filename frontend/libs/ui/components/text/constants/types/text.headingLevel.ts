import type { TEXT_AS } from "../text.as";

export type TextHeadingLevel =
  | typeof TEXT_AS.H1
  | typeof TEXT_AS.H2
  | typeof TEXT_AS.H3
  | typeof TEXT_AS.H4
  | typeof TEXT_AS.H5
  | typeof TEXT_AS.H6;
