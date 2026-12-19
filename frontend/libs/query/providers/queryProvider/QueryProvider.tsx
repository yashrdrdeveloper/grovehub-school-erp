import { QueryClientProvider } from "@tanstack/react-query";
import { useState } from "react";
import type React from "react";
import { createQueryClient } from "../../queryClient";
import type { QueryProviderProps } from "../../types/queryClient";

export const QueryProvider = (props: QueryProviderProps): React.JSX.Element => {
  const { children, client } = props;
  const [defaultClient] = useState(createQueryClient);
  return <QueryClientProvider client={client ?? defaultClient}>{children}</QueryClientProvider>;
};
