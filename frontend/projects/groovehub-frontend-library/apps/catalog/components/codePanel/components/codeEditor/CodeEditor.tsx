import type React from "react";
import CodeMirror from "@uiw/react-codemirror";
import { javascript } from "@codemirror/lang-javascript";
import { EditorView } from "@codemirror/view";
import styles from "./styles/CodeEditor.module.css";
import type { CodeEditorProps } from "./types/codeEditor.props";

export const CodeEditor: React.FC<CodeEditorProps> = (props) => {
  const { code, onChange, theme } = props;
  const extensions = [javascript({ jsx: true, typescript: true }), EditorView.lineWrapping];

  return (
    <CodeMirror
      aria-label={__("Edit example JSX")}
      basicSetup={{ foldGutter: true, lineNumbers: true, highlightActiveLine: true }}
      className={styles.editor}
      extensions={extensions}
      height="min(64vh, 42rem)"
      onChange={onChange}
      theme={theme}
      value={code}
    />
  );
};
