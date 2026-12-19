import type { UseQueryResult } from "@tanstack/react-query";
import type { QueryOptions } from "../../../providers/queryProvider/types/queryOptions";

export type UseQuery = <Data, ErrorType = Error>(options: QueryOptions<Data>) => UseQueryResult<Data, ErrorType>;
