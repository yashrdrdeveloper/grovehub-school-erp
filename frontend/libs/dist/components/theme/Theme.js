import { jsx as _jsx } from "react/jsx-runtime";
import { ThemeProvider } from "../../providers/themeProvider";
import { ThemeToggle } from "./components/themeToggle";
const ThemeRoot = (props) => _jsx(ThemeProvider, { ...props });
export const Theme = Object.assign(ThemeRoot, { Toggle: ThemeToggle });
