declare module "virtual:labs" {
  const labs: import("./labs").Lab[];
  export default labs;
}

declare module "virtual:interview" {
  type Loader<T> = () => Promise<{ default: T }>;
  type Material = import("./interview/rules").Material;
  type Written = Record<string, import("./interview/rules").Written>;
  export const roles: { id: string; name: string; why: string; rounds: string[]; labs: string[] }[];
  export const material: Record<string, Record<string, string[]>>;
  export const systems: Record<string, Loader<Material>>;
  export const systemsWritten: Record<string, Loader<Written>>;
  export const reviews: Record<string, Loader<Material>>;
  export const reviewsWritten: Record<string, Loader<Written>>;
}

declare module "virtual:cases" {
  const cases: Record<string, () => Promise<{ default: import("./case/content").Case }>>;
  export default cases;
}
