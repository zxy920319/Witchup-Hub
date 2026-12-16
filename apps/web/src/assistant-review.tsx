import { useEffect, useState, useCallback, useRef } from "react";
import { t } from "./pwa-language";

type Device = {deviceId:string; leaseId:string; available:boolean; model:string};
type Entry = {reviewId:string; version:string; deviceId:string; generatedAt:string; model:string; state:string; report:Record<string,string[]>|null};
const statuses:Record<string,string>={queued:t("Queued","排队中"),running:t("Reviewing","审核中"),stale:t("Expired","已失效"),unknown:t("Needs reconciliation","待核对")};
const fields = {issues:t("Issues","问题"),evidence:t("Evidence","原文依据"),impact:t("Impact","影响"),suggestions:t("Suggestions","建议"),unverified:t("Not verified","待核实")};

export function AssistantReview({csrf,project,ticket}:{csrf:string;project:string;ticket?:string}){
 const key="assistant-device:"+project;
 const [device,select]=useState(()=>sessionStorage.getItem(key)||"");
 const [devices,setDevices]=useState<Device[]>([]);
 const [entries,setEntries]=useState<Entry[]>([]);
 const [version,setVersion]=useState("");
 const [error,setError]=useState("");
 const [busy,setBusy]=useState(false);
 const sequence=useRef(0);
 const api=useCallback(async(action:string,body:object={})=>{
   const res=await fetch("/owner/assistant",{method:"POST",headers:{"X-CSRF-Token":csrf,"Content-Type":"application/json"},
     body:JSON.stringify({action,projectId:project,...body}),signal:AbortSignal.timeout(6000)});
   if(!res.ok) throw Error();
   return res.json();
 },[csrf,project]);
 const refresh=useCallback(async()=>{
   const seq=++sequence.current;
   try{
     const [list,history]=await Promise.all([api("list"),ticket?api("history",{ticketId:ticket}):{reviews:[],version:""}]);
     if(seq!==sequence.current)return;
     if(!Array.isArray(list??[])||!Array.isArray(history?.reviews)||typeof history.version!=="string")throw Error();
     setDevices(list??[]);setEntries(history.reviews);setVersion(history.version);
   }catch{
     if(seq===sequence.current){setDevices([]);setEntries([]);setVersion("")}
   }
 },[api,ticket]);
 useEffect(()=>{
   let active=true, timer:number;
   async function poll(){await refresh();if(active)timer=window.setTimeout(poll,3000)}
   void poll();
   return ()=>{active=false;sequence.current++;clearTimeout(timer)};
 },[refresh]);
 const current=devices.find(d=>d.deviceId===device);
 function choose(id:string){select(id);sessionStorage.setItem(key,id);setError("")}
 async function submit(action:string,body:object){
   if(busy)return;
   setBusy(true);setError("");
   try{
     await api(action,{requestId:crypto.randomUUID(),...body});
     if(action==="revoke")choose("");
     if(action==="pair")choose((body as {deviceId:string}).deviceId);
   }catch{setError(t("Request failed. Check access, device and ticket version.","请求未成功，请检查授权、设备与任务版本。"))}
   finally{await refresh();setBusy(false)}
 }
 const codex=current?.model==="Codex (OpenAI)";
 const pending=entries.some(e=>e.version===version && ["running","queued"].includes(e.state));
 return <section className="assistant-review">
   <div className="assistant-bar">
     <strong>Assistant</strong>{current?.available && <small>{codex?t("New Codex session · OpenAI","新建 Codex 会话 · OpenAI"):t("Local only","仅本地")}</small>}
     <select aria-label={t("Paired device","已配对设备")} value={current?device:""} onChange={e=>choose(e.target.value)}>
       <option value="">{t("Select device","选择设备")}</option>
       {devices.map(d=><option key={d.deviceId} value={d.deviceId}>{d.deviceId.slice(0,8)} · {d.available?d.model:t("Unavailable","不可用")}</option>)}
     </select>
     {current?.available && version && <button type="button" disabled={busy||pending} onClick={()=>{
       if(codex&&!confirm(t("Start a new Codex session? This sends the ticket title, description, scope and acceptance criteria to OpenAI. Project instructions and linked specs are excluded.","新建 Codex 会话？本次将把任务标题、描述、范围和验收条件发送至 OpenAI。不发送项目指令或关联 Spec。")))return;
       void submit("review",{deviceId:device,leaseId:current.leaseId,ticketId:ticket,snapshotId:version,...(codex?{confirmCodex:true}:{})});
     }}>{t("Review ticket","审核该 Ticket")}</button>}
   </div>
   {!ticket && <details open={!devices.length}><summary>{t("Pair or revoke","配对或撤权")}</summary>
     <p>{t("Verify the device ID and fingerprint from your local pair command.","在 Windows 开始菜单打开 Witchup Assistant - Pair，核对设备 ID 和完整指纹。")}<br/>{project}</p>
     <form onSubmit={e=>{
       e.preventDefault();
       const data=new FormData(e.currentTarget);
       const deviceId=String(data.get("deviceId")).trim(),fingerprint=String(data.get("fingerprint")).trim();
       if(confirm([t("Pair this device for ticket reviews? Codex requires separate confirmation.","为本项目配对审核设备？使用 Codex 时还需单独确认。"),project,deviceId,fingerprint].join("\n")))
         void submit("pair",{deviceId,fingerprint});
     }}>
       <input required name="deviceId" placeholder="Device UUID" maxLength={36}/>
       <input required name="fingerprint" placeholder="SHA-256" pattern="[a-f0-9]{64}"/>
       <button disabled={busy}>{t("Pair","配对")}</button>
     </form>
     {current && <button type="button" disabled={busy} onClick={()=>{if(confirm(t("Revoke device?","撤销设备授权？")+" "+device))void submit("revoke",{deviceId:device})}}>{t("Revoke","撤权")}</button>}
   </details>}
   {error && <p role="alert">{error}</p>}
   {entries.map(e=><details key={e.reviewId}>
     <summary>{e.model} · {e.report?t("Review report","审核报告"):statuses[e.state]||e.state}
     {e.version!==version && t(" · Older version — review again"," · 旧版本，请复核")}</summary>
     <small>{e.deviceId} · {e.version} · {e.generatedAt && new Date(e.generatedAt).toLocaleString()}</small>
     {e.report && Object.entries(fields).map(([field,label])=><div key={field}><strong>{label}</strong><p>{e.report![field].join("\n")||"—"}</p></div>)}
   </details>)}
 </section>
}
