export interface PlaygroundUser {
  id: number;
  firstName: string;
  lastName: string;
  email: string;
  image: string;
}

export interface PlaygroundUserSearchResponse {
  users: readonly PlaygroundUser[];
  total: number;
  skip: number;
  limit: number;
}
