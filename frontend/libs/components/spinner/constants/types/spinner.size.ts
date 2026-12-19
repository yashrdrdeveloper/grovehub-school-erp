import type { SPINNER_SIZE } from "../spinner.size";

export type SpinnerSize = (typeof SPINNER_SIZE)[keyof typeof SPINNER_SIZE];
