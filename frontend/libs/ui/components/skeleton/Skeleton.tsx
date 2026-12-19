import type React from "react";
import { cn } from "../../helpers/cn";
import { SKELETON_CLASSES } from "./styles/skeleton.classes";
import { SKELETON_DATA_SLOT, SKELETON_ROLE } from "./constants/skeleton.accessibility";
import type { SkeletonProps } from "./types/skeleton.props";

export const Skeleton: React.FC<SkeletonProps> = (props) => {
  const { className, label, ...rest } = props;
  return <div aria-hidden={label === undefined} aria-label={label} className={cn(SKELETON_CLASSES, className)} data-slot={SKELETON_DATA_SLOT} role={SKELETON_ROLE} {...rest} />;
};
