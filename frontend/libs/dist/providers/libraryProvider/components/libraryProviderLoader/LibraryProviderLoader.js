import { jsx as _jsx } from "react/jsx-runtime";
import { Spinner, SPINNER_SIZE } from "../../../../components/spinner";
export const LibraryProviderLoader = () => (_jsx("div", { className: "flex min-h-screen items-center justify-center", children: _jsx(Spinner, { label: "Initializing UI library", size: SPINNER_SIZE.MD }) }));
