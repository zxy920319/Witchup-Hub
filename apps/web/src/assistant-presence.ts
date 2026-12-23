export type Row = { needs?:string[]; project: string; name: string; device: string; online: boolean; model: string };

// A malformed record must not disappear during project filtering and look like an empty list.
export function presenceRows(data: unknown): Row[] | null {
  if (!Array.isArray(data)) return null;
  return data.every(r => r && typeof r.project === "string" && r.project.trim() &&
    typeof r.device === "string" && r.device.trim() && typeof r.name === "string" &&
    (r.needs===undefined || (Array.isArray(r.needs)&&r.needs.every((key:unknown)=>typeof key==="string"))) && typeof r.model === "string" && typeof r.online === "boolean") ? data : null;
}
