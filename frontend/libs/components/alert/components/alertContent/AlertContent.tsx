import type React from "react";
import { AlertDescription } from "../alertDescription/AlertDescription";
import { AlertTitle } from "../alertTitle/AlertTitle";
import type { AlertContentProps } from "./types/alertContent.props";

export const AlertContent: React.FC<AlertContentProps> = (props) => {
  const { description, title } = props;
  if (title === undefined || title === null || title === false) return <AlertDescription>{description}</AlertDescription>;
  return <><AlertTitle>{title}</AlertTitle><AlertDescription>{description}</AlertDescription></>;
};
