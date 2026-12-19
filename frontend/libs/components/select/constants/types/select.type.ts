import type { SELECT_TYPE } from "../select.type";

export type SelectType = (typeof SELECT_TYPE)[keyof typeof SELECT_TYPE];
