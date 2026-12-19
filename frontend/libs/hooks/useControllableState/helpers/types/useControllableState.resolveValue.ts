export type ResolveControllableStateValue = <Value>(
  next: Value | ((previous: Value) => Value),
  current: Value,
) => Value;

