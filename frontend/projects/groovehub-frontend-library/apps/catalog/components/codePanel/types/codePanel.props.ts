export interface CodePanelProps {
  code: string;
  onChange: (code: string) => void;
  theme: "dark" | "light";
}
