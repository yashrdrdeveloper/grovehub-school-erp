import { jsx as _jsx } from "react/jsx-runtime";
import { QueryClientProvider } from "@tanstack/react-query";
import { useState } from "react";
import { createQueryClient } from "./helpers/queryProvider";
export const QueryProvider = (props) => {
    const { children, client } = props;
    const [defaultClient] = useState(createQueryClient);
    return _jsx(QueryClientProvider, { client: client ?? defaultClient, children: children });
};
