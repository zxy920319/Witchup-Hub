export function mountCentre(root: HTMLElement, request:(name:string,body?:unknown)=>Promise<unknown>, onCount:(n:number)=>void):{destroy():void};
