import type { LinkProps } from "../types/link.props";

export const getResolvedLinkRel = (
  external: boolean,
  rel: LinkProps["rel"],
): LinkProps["rel"] => {
  if (rel !== undefined || !external) return rel;

  return "noreferrer";
};

export const getResolvedLinkTarget = (
  external: boolean,
  target: LinkProps["target"],
): LinkProps["target"] => {
  if (target !== undefined || !external) return target;

  return "_blank";
};
