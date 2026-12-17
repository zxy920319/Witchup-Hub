import {useEffect,useRef,useState} from "react";
import {Bot} from "lucide-react";
import {t} from "./pwa-language";
import {AssistantReview} from "./assistant-review";
import "./assistant-status.css";

type Row={project:string;name:string;device:string;online:boolean;model:string};
export function AssistantStatus({csrf,project,manage}:{csrf?:string;project?:string;manage?:()=>void}){
 const [rows,setRows]=useState<Row[]|null>(null);
 const [open,setOpen]=useState(false);
 const dialog=useRef<HTMLDialogElement>(null);
 useEffect(()=>{
   let active=true,timer:number,polling=false;
   async function load(){
     if(!active||polling)return;
     clearTimeout(timer);
     if(!csrf || !navigator.onLine){setRows(null);return}
     polling=true;
     try{
       const res=await fetch("/owner/assistant",{method:"POST",headers:{"X-CSRF-Token":csrf,"Content-Type":"application/json"},body:JSON.stringify({action:"presence"}),signal:AbortSignal.timeout(5000)});
       if(!res.ok)throw Error();
       const data=await res.json();
       if(active)setRows(Array.isArray(data)&&data.every(r=>typeof r.online==="boolean"&&typeof r.device==="string")?data:null);
     }catch{if(active)setRows(null)}
     finally{polling=false;if(active)timer=window.setTimeout(load,5000)}
   }
   void load();
   const events=["online","offline","focus","assistant-changed"];
   events.forEach(name=>window.addEventListener(name,load));
   return ()=>{active=false;clearTimeout(timer);events.forEach(name=>window.removeEventListener(name,load))};
 },[csrf]);
 const scope=project?rows?.filter(r=>r.project===project):rows;
 const selected=scope?.find(r=>sessionStorage.getItem("assistant-device:"+r.project)===r.device);
 const online=project&&selected?selected.online:scope?.some(r=>r.online);
 const ready=project&&selected?selected.online&&selected.model:scope?.some(r=>r.online&&r.model);
 const label=!scope?t("Unknown","状态未知"):!scope.length?t("Not paired","未配对"):!online?t("Offline","离线"):!ready?t("Model not ready","模型未就绪"):project&&!selected?t("Online · select","在线 · 未选择"):t("Connected","已连接");
 return <>
   <button type="button" className="wa-presence" data-state={ready?"ready":online?"waiting":"off"} title={"Assistant · "+label} aria-label={"Assistant · "+label} onClick={()=>{
     if(manage){manage();return}
     setOpen(true);dialog.current?.showModal()
   }}>
     <Bot size={17} aria-hidden="true"/><span>Assistant</span><i/><small>{label}</small>
   </button>
   {!manage&&<dialog closedby="any" className="wa-devices" ref={dialog} onClose={()=>setOpen(false)} aria-label="Assistant">
     <header><strong>Assistant</strong><button type="button" onClick={()=>dialog.current?.close()}>{t("Close","关闭")}</button></header>
     {!rows?<p>{t("Status unavailable","暂时无法获取状态")}</p>:!rows.length?<p>{t("Open Connect Hub from the Windows Start menu.","请从 Windows 开始菜单打开「连接 Hub」。")}</p>:open&&Array.from(new Map(rows.map(r=>[r.project,r.name]))).map(([id,name])=><section key={id}><h3>{name}</h3><AssistantReview project={id} csrf={csrf||""}/></section>)}
   </dialog>}
 </>
}
