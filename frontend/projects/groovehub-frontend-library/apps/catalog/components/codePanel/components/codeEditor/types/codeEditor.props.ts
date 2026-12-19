export interface CodeEditorProps {
  code: string;
  onChange: (code: string) => void;
  theme: "dark" | "light";
}
