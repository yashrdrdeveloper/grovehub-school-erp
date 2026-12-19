import type { UseMutationResult } from "@tanstack/react-query";
import type { MutationOptions } from "../../query/types/queryOptions";

export type UseMutation = <Data, Variables, ErrorType = Error>(options: MutationOptions<Data, Variables>) => UseMutationResult<Data, ErrorType, Variables>;
