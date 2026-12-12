export function boardScope<T>(cards:T[],nodes:unknown[],options?:{
  parentId?:string|null;
  nodeId?:string|null;
  view?:'level'|'aggregate';
  history?:boolean;
}):T[];
