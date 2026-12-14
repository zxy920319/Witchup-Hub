import {createHash} from 'node:crypto';
export type ErrorDetails={field?:string;object_id?:string;related_ids?:string[];reason?:string;size_bytes?:number;limit_bytes?:number};
export class CommandError extends Error {status:number;details?:ErrorDetails;constructor(status:number,code:string,details?:ErrorDetails){super(code);this.status=status;if(details)this.details=details;}}
export const digest=(value:string)=>createHash('sha256').update(value).digest('hex');
