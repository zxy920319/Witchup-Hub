import {useLive} from "./live";
import { useEffect, useState, useCallback, useRef } from "react";
import { t } from "./pwa-language";

type Question={text:string;context?:string;options?:string[];recommended?:string};
function Decision({question:q,busy,answer}:{question:Question;busy:boolean;answer:(value:string)=>void}){
 const [reply,setReply]=useState("");
 const [later,setLater]=useState(false);
 if(later)return <button type="button" onClick={()=>setLater(false)}>{t("View question","查看问题")}</button>;
 return <form className="development-question" onSubmit={e=>{e.preventDefault();if(!busy&&reply.trim())answer(reply.trim())}}>
   <strong>{q.text==="请补充这项需求，再重新评审"?t("What should the assistant do?","你希望怎么处理？"):q.text}</strong>
   {q.context && <p>{q.context.replace(/^ticket-rubric · [DFTUBIX] · Codex · 需要你处理 · 0 个文件有变化。/,"")}</p>}
   {q.options?.map(option=><button type="button" disabled={busy} key={option} aria-pressed={reply===option} onClick={()=>setReply(option)}>
     {option}{option===q.recommended?t(" · Recommended"," · 推荐"):""}
   </button>)}
   <textarea aria-label={t("Your answer","你的回答")} disabled={busy} maxLength={1000} value={reply} onChange={e=>setReply(e.target.value)} placeholder={q.options?.length?t("Choose or type an answer","可点选后修改，也可以直接输入回答"):t("Type your answer. Do not include secrets.","请输入回答，请勿填写密码或密钥")}/>
   <div><button disabled={busy||!reply.trim()}>{t("Answer and continue","回答并继续")}</button>
   <button type="button" disabled={busy} onClick={()=>setLater(true)}>{t("Later","稍后处理")}</button></div>
 </form>
}
type Device = {computer?:string;canDeliver?:boolean;workspace:boolean;development:boolean; deviceId:string; leaseId:string; available:boolean; model:string};
type Entry = {reviewId:string; version:string; deviceId:string; generatedAt:string; model:string; state:string; report:Record<string,string[]>|null};
const statuses:Record<string,string>={queued:t("Queued","排队中"),running:t("Reviewing","审核中"),stale:t("Expired","已失效"),unknown:t("Needs reconciliation","待核对")};
const fields = {issues:t("Issues","问题"),evidence:t("Evidence","原文依据"),impact:t("Impact","影响"),suggestions:t("Suggestions","建议"),unverified:t("Not verified","待核实")};

export function AssistantReview({csrf,project,ticket,pairing}:{csrf:string;project:string;ticket?:string;pairing?:string}){
 const [incoming,fingerprint,mode]=(pairing||"").split(".");
 const [code,setCode]=useState("");
 useEffect(()=>{
   if(!/^[a-f0-9-]{36}$/.test(incoming)||!/^[a-f0-9]{64}$/.test(fingerprint))return;
   const bytes=new TextEncoder().encode([location.origin,project,incoming,fingerprint,...(mode==="workspace"?["workspace"]:[])].join("|"));
   void crypto.subtle.digest("SHA-256",bytes).then(hash=>{
     const text=Array.from(new Uint8Array(hash).slice(0,6),n=>n.toString(16).padStart(2,"0")).join("").toUpperCase();
     setCode(text.match(/.{4}/g)!.join(" "));
   });
 },[incoming,fingerprint,project,mode]);
 const key="assistant-device:"+project;
 const [choice,select]=useState({key,id:sessionStorage.getItem(key)||""});
 const preferred=choice.key===key?choice.id:sessionStorage.getItem(key)||"";
 const [devices,setDevices]=useState<Device[]>([]);
 const [entries,setEntries]=useState<Entry[]>([]);
 const [dispatch,setDispatch]=useState<{id:string;device:string;state:string;sequence:number;codexThread?:string;question?:Question;tests:string;execution?:string}|null>(null);
 const [ticketVersion,setTicketVersion]=useState(0);
 const [ready,setReady]=useState(false);
 const [codeTicket,setCodeTicket]=useState(false);
 const [delivery,setDelivery]=useState(false);
 const [agent,setAgent]=useState("");
 const [version,setVersion]=useState("");
 const [error,setError]=useState("");
 const [busy,setBusy]=useState(false);
 const sequence=useRef(0);
 const api=useCallback(async(action:string,body:object={})=>{
   const res=await fetch("/owner/assistant",{method:"POST",headers:{"X-CSRF-Token":csrf,"Content-Type":"application/json"},
     body:JSON.stringify({action,projectId:project,...body}),signal:AbortSignal.timeout(6000)});
   if(!res.ok)throw Error((await res.json().catch(()=>({}))).reason||"unknown");
   return res.json();
 },[csrf,project]);
 const refresh=useCallback(async()=>{
   const seq=++sequence.current;
   try{
     const [list,history]=await Promise.all([api("list"),ticket?api("history",{ticketId:ticket}):{reviews:[],version:""}]);
     if(seq!==sequence.current)return;
     if(!Array.isArray(list??[])||!Array.isArray(history?.reviews)||typeof history.version!=="string")throw Error();
     setDevices(list??[]);setEntries(history.reviews);setVersion(history.version);
     setCodeTicket(history.code===true);setTicketVersion(history.ticketVersion);setReady(history.ready);setDispatch(history.dispatch);
   }catch{
     if(seq===sequence.current){setDevices([]);setEntries([]);setVersion("");setReady(false);setDispatch(null)}
   }
 },[api,ticket]);
 useEffect(()=>{
   setDelivery(false);
   void refresh();
   return ()=>{sequence.current++};
 },[refresh]);
 useEffect(()=>{
   if(!dispatch||!["queued","reserved","running","needs_input","answered","waiting","review","unknown"].includes(dispatch.state)||busy)return;
   const timer=setInterval(()=>void refresh(),10000);
   return ()=>clearInterval(timer);
 },[dispatch?.state,busy,refresh]);
 useLive("assistant board",()=>void refresh(),busy);
 const device=preferred || (devices.length===1 ? devices[0].deviceId : "");
 const current=devices.find(d=>d.deviceId===device);
 function choose(id:string){setDelivery(false);select({key,id});sessionStorage.setItem(key,id);window.dispatchEvent(new Event("assistant-changed"));setError("")}
 async function submit(action:string,body:object){
   if(busy)return;
   setBusy(true);setError("");
   try{
     await api(action,{requestId:crypto.randomUUID(),...body});
     if(action==="revoke"||action==="disconnect")choose("");
     if(action==="pair"||action==="pairWorkspace")choose((body as {deviceId:string}).deviceId);
   }catch(err){
     const errors:Record<string,string>={
       offline:t("Device offline or permission revoked.","设备已离线、租约变化或授权已撤销。"),
       changed:t("Ticket or instructions changed. Review before retrying.","任务状态、版本、指令或 Spec 已变化，请重新核对。"),
       blocked:t("Check dependencies and acceptance criteria.","请核对依赖和验收条件。"),
       duplicate:t("A request already exists. Check its status.","已有派发请求，请核对状态。")
     };
     setError(errors[(err as Error).message]||t("Request failed. Check access, device and ticket version.","请求未成功，请检查授权、设备与任务版本。"))}
   finally{await refresh();setBusy(false)}
 }
 const external=current?.model.startsWith("API · ");
 const codex=current?.model==="Codex (OpenAI)";
 const pending=entries.some(e=>e.version===version && ["running","queued"].includes(e.state));
 return <section className="assistant-review">
   <div className="assistant-bar">
     <strong>Assistant</strong>{current?.available && <small>{external?t("Custom API","自定义接口"):codex?t("New Codex session · OpenAI","新建 Codex 会话 · OpenAI"):t("Local only","仅本地")}</small>}
     <select aria-label={t("Paired device","已配对设备")} value={current?device:""} onChange={e=>choose(e.target.value)}>
       <option value="">{t("Select device","选择设备")}</option>
       {devices.map(d=><option key={d.deviceId} value={d.deviceId}>{d.computer||d.deviceId.slice(0,8)} · {d.available?d.model:d.development?t("Codex development","Codex 开发可用"):t("Unavailable","不可用")}</option>)}
     </select>
     {current?.available && version && <button type="button" disabled={busy||pending} onClick={()=>{
       if(external&&!confirm(t("Send only the ticket and criteria to ","仅将本票内容与验收条件发送至 ")+current.model+" ?"))return;
       if(codex&&!confirm(t("Start a new Codex session? This sends the ticket title, description, scope and acceptance criteria to OpenAI. Project instructions and linked specs are excluded.","新建 Codex 会话？本次将把任务标题、描述、范围和验收条件发送至 OpenAI。不发送项目指令或关联 Spec。")))return;
       void submit("review",{deviceId:device,leaseId:current.leaseId,ticketId:ticket,snapshotId:version,...(codex?{confirmCodex:true}:external?{confirmEndpoint:current.model}:{})});
     }}>{t("Review only","仅评审工单")}</button>}
   </div>
   {ticket && dispatch && <div className="assistant-bar">
     <strong>{t("Development","开发请求")} · Codex</strong>
     <small title={dispatch.id}>{dispatch.id.slice(0,8)} → {devices.find(d=>d.deviceId===dispatch.device)?.computer||dispatch.device.slice(0,8)}</small>
     {dispatch.codexThread && /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/i.test(dispatch.codexThread) &&
       <a className="open-codex-session" href={"codex://threads/"+dispatch.codexThread} title={t("Use on the computer running this task","请在执行任务的电脑上打开")}>{t("Open in local Codex","在本机 Codex 打开会话")}</a>}
     {dispatch.state==="queued"?<>
       <span>{t("Queued · not started","等待领取 · 尚未启动")}</span>
       <button type="button" disabled={busy} onClick={()=>void submit("cancelDevelopment",{ticketId:ticket,requestId:dispatch.id})}>{t("Cancel request","取消派发")}</button>
     </>:dispatch.state==="cancelled"?t("Cancelled","已取消"):<span>{{needs_input:t("Needs you","需要你处理"),answered:t("Answer saved · waiting for computer","回答已保存 · 等待电脑继续"),waiting:t("Waiting · automatic retry","等待外部条件 · 自动重试"),done:t("Closed","已关票"),expired:t("Expired","已失效"),reserved:t("Reserved","已领取"),running:t("Running","执行中"),unknown:t("Reconcile","待核对"),failed:t("Failed","失败"),stopped:t("Stopped","已停止"),review:t("Review changes","待核对修改")}[dispatch.state]} {dispatch.tests==="passed"?t("Tests passed","测试通过"):dispatch.tests==="failed"?t("Tests failed","测试失败"):dispatch.state==="review"?t("Tests not verified","测试未核实"):null}</span>}
   </div>}
   {ticket && dispatch?.state==="needs_input" && dispatch.question &&
     <Decision key={dispatch.id+":"+dispatch.sequence} question={dispatch.question} busy={busy} answer={reply=>void submit("answerDevelopment",{ticketId:ticket,requestId:dispatch.id,sequence:dispatch.sequence,reply})}/>}
   {ticket && version && current?.development && !["queued","reserved","running","needs_input","answered","waiting","unknown","review","done"].includes(dispatch?.state??"") && <div className="assistant-bar development-start">
     <select aria-label={t("Development agent","开发 Agent")} value={agent} onChange={e=>setAgent(e.target.value)}>
       <option value="">{t("Select development agent","选择开发 Agent")}</option>
       <option value="codex">Codex</option>
     </select>
     {codeTicket && current.canDeliver && <label><input type="checkbox" checked={delivery} disabled={busy} onChange={e=>setDelivery(e.target.checked)}/>{t("Code tickets · push a new branch, draft a PR and close after verified merge (no release)","代码票 · 推送新分支并创建草稿 PR，人工合并后核验关票（不发布）")}</label>}
     <button type="button" disabled={busy||!agent||!ready||(delivery&&(!current.canDeliver||!codeTicket))} onClick={()=>{
       if(!confirm([t("Dispatch development to Codex?","确认派发给 Codex 开发？"),ticket,current.computer||device,delivery?t("Authorize draft PR and closure after merge. No release.","允许推送新分支、创建草稿 PR 和合并后验收关票，不发布。"):"",
         t("This permits editing the isolated task workspace. Ticket, instructions and specs may go to OpenAI. Expires in two minutes if unclaimed.","允许修改任务隔离工作区，任务、指令和 Spec 可能发送至 OpenAI。两分钟未领取自动失效。")].join("\n")))return;
       void submit("develop",{ticketId:ticket,deviceId:device,leaseId:current.leaseId,snapshotId:version,ticketVersion,agent,delivery,confirmDevelopment:true});
     }}>{t("Run on computer","派发到电脑执行")}</button>
     {!ready && <small>{t("Requires a ready to-do leaf with satisfied dependencies.","仅可派发依赖已满足、已准备的待办子任务。")}</small>}
   </div>}
   {!ticket && <>
     {pairing && code && !devices.some(d=>d.deviceId===incoming) ?
       <div className="assistant-pair">
         <strong>{t("Connect this PC","连接这台电脑")}</strong>
         <p>{t("Only continue if you opened Assistant on this PC and the codes match.","请确认是你刚刚在这台电脑发起了配对，且两边的短码一致。")}</p>
         <output>{code}</output>
         {mode==="workspace" ? <>
          <p>{t("Receive review requests for all current and future projects until you disconnect. This does not grant file access.","这台电脑将接收现有和未来所有项目的审核任务，直到你断开连接。不会开放本机文件。")}</p>
          <button type="button" disabled={busy} onClick={()=>submit("pairWorkspace",{deviceId:incoming,fingerprint})}>{t("Connect this computer","连接这台电脑")}</button>
         </> : <><p>{t("Allows review requests in this project. Sending a ticket to OpenAI requires a separate confirmation.","允许此设备接收本项目的审核请求。每次发送给 OpenAI 前会另行确认。")}</p>
         <button type="button" disabled={busy} onClick={()=>submit("pair",{deviceId:incoming,fingerprint})}>{t("Codes match, connect","短码一致，确认连接")}</button></>}
       </div> :
       <p>{devices.some(d=>d.deviceId===incoming)?t("Already paired. Start Assistant to go online.","这台电脑已配对。启动 Assistant 即可上线。"):t("Check Settings → Device connection in WuMode. Only legacy Witchup Assistant uses Start → Witchup Assistant → Connect Hub and code comparison.","使用 WuMode 时，请先在「设置 → 设备连接」检查这台电脑。这里只列出当前项目的助手设备。仅旧版 Witchup Assistant 使用「开始 → Witchup Assistant → 连接 Hub」核对短码。")}</p>}
     {current && <button type="button" disabled={busy} onClick={()=>{if(current.workspace){if(confirm(t("Disconnect this computer from all projects?","断开这台电脑与所有项目的连接？")))void submit("disconnect",{deviceId:device});return}if(confirm(t("Disconnect this device from this project?","断开这台设备与当前项目的连接？")+" "+device))void submit("revoke",{deviceId:device})}}>{t("Disconnect","断开连接")}</button>}
   </>}
   {error && <p role="alert">{error}</p>}
   {entries.map(e=><details key={e.reviewId}>
     <summary>{e.model} · {e.report?t("Review report","审核报告"):statuses[e.state]||e.state}
     {e.version!==version && t(" · Older version — review again"," · 旧版本，请复核")}</summary>
     <small>{e.deviceId} · {e.version} · {e.generatedAt && new Date(e.generatedAt).toLocaleString()}</small>
     {e.report && Object.entries(fields).map(([field,label])=><div key={field}><strong>{label}</strong><p>{e.report![field].join("\n")||"—"}</p></div>)}
   </details>)}
 </section>
}
