import {useRef, useState} from "react";
import {t} from "./pwa-language";
import {boardRoute} from "./board-route";
import "./automation-runs.css";

type Summary = {run_id:string; title:string; created_at:string; status:string};
type Preview = {acceptance?:string[];instruction_revision?:number};
type Proposal = {title:string;acceptance:string[];duplicate_reason:string;duplicate_of?:string};
type Entry = {seq:number; step_id:string; event:string; at:string; effect_id?:string;
  detail: {label?:string; after?:number; ready?:boolean;fields?:string[];previous?:Preview;current?:Preview} | string | number};
type Run = {run_id:string; revision_id:string; actor_id:string; events:Entry[];
  progress:{cursor:number;status:string;wait_reason?:string;
    planning?:{analysis?:{missing:string[];reason:string};plan?:{items:Proposal[]}};
    assignment?:{step_id:string;expires_at:string}}};

const labels:Record<string,string> = {
  waiting_ai:t("Waiting for AI","等待 AI"),
  waiting_device:t("Waiting for Assistant","等待 Assistant"),
  plan_ready:t("Candidate plan ready","候选计划已生成"),
  planning_snapshot:t("Planning inputs recorded","已记录规划依据"),
  lookup:t("Checked for duplicates","已查找重复任务"),
  recompute_required:t("Recalculation needed","需要重新计算"),
  unrelated_change:t("Planning inputs unchanged","规划依据未变"),
  requirements_changed:t("Requirements changed","规划依据已变化"),
  parent_unavailable:t("Parent unavailable","父卡不可用"),
  missing_fields:t("Missing details","缺少信息"),
  acceptance:t("Acceptance criteria","验收条件"),
  instruction:t("Instructions","项目指令"),
  candidates:t("Similar tickets","相似任务"),
  children:t("Existing children","已有子卡"),
  needs_input:t("Needs input","需要补充信息"),
  paused:t("Paused","已暂停"),
  cancelled:t("Cancelled","已取消"),
  succeeded:t("Completed","已完成"),
  loaded:t("Read ticket","已读取任务"),
  invoke:t("Called from chat","对话主动调用"),
  assigned:t("Assigned to AI","已交给 AI"),
  expired:t("Assignment expired","领取已过期"),
  skipped:t("Condition not met","条件未满足"),
  analyzed:t("Analysis received","已收到分析"),
  unchanged:t("Label already present","标签已存在"),
  label_added:t("Label added","已追加标签"),
  pause:t("Paused","暂停"), resume:t("Resumed","恢复"),
  retry:t("Retried","重试"), cancel:t("Stopped","已停止"),
};

function ChangeDetails({detail}:Pick<Entry,"detail">){
  if(!detail || typeof detail!=="object" || !detail.fields)return null;
  const {previous,current}=detail;
  return <div>
    {detail.fields.map(k=>labels[k] || k).join(" · ")}
    {current?.instruction_revision!==undefined && <div>v{previous?.instruction_revision} → v{current.instruction_revision}</div>}
    {current?.acceptance && <div>
      <del>{previous?.acceptance?.join(" · ") || "—"}</del> → <ins>{current.acceptance.join(" · ") || "—"}</ins>
    </div>}
  </div>
}

export function AutomationRuns({csrf,project,ticket}:{csrf:string;project:string;ticket:string}){
  const [runs,setRuns]=useState<Summary[]>([]);
  const [view,setView]=useState<Run>();
  const [offset,setOffset]=useState(0);
  const [busy,setBusy]=useState(false);
  const [error,setError]=useState("");
  const pending=useRef<{id:string;cursor:number;key:string} | null>(null);

  async function post<T>(body:object):Promise<T>{
    const res=await fetch("/app/board/automation",{
      method:"POST",cache:"no-store",
      headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},
      body:JSON.stringify({project_id:project,...body}),
    });
    if(!res.ok) throw new Error();
    return res.json();
  }
  async function load(page:number,id?:string,stop=false){
    if(busy)return;
    setBusy(true);
    setError("");
    try {
      if(stop && id && view?.run_id===id){
        const cursor=view.progress.cursor;
        if(!pending.current || pending.current.id!==id || pending.current.cursor!==cursor)
          pending.current={id,cursor,key:crypto.randomUUID()};
        await post({kind:"run",request_id:pending.current.key,request:{
          action:"cancel",run_id:id,ticket_id:ticket,cursor,reason:"Owner stopped remaining steps"
        }});
        pending.current=null;
      }
      const list=await post<Summary[]>({kind:"runs",request:{ticket_id:ticket},offset:page});
      setOffset(page);
      setRuns(list);
      if(!id){setView(undefined);return}
      const get=(cursor:number)=>post<Run>({kind:"run",request:{action:"get",run_id:id,ticket_id:ticket,cursor}});
      const run=await get(0);
      // Do not mix later changes into this observed control version.
      while(run.events.length && run.events[run.events.length-1].seq<run.progress.cursor){
        const next=await get(run.events[run.events.length-1].seq);
        if(!next.events.length)throw new Error();
        run.events.push(...next.events.filter(e=>e.seq<=run.progress.cursor));
      }
      setView(run);
    }catch{
      setView(undefined);
      setError(t("Refresh to check the latest state before trying again.","请刷新核对最新状态后再试。"));
    }finally{setBusy(false)}
  }
  const assignment=view?.progress.assignment;
  const planning=view?.progress.planning;
  const wait=view?.progress.wait_reason;
  return <details className="detail-review automation-runs"
    onToggle={e=>{if(e.currentTarget.open)void load(0)}}>
    <summary>{t("Automation runs","自动化运行")}</summary>
    <div className="run-controls">
      <button disabled={busy} onClick={()=>load(offset,view?.run_id)}>{t("Refresh","刷新")}</button>
      {offset>0 && <button disabled={busy} onClick={()=>load(offset-25)}>{t("Newer","较新")}</button>}
      {runs.length===25 && <button disabled={busy} onClick={()=>load(offset+25)}>{t("Older","较早")}</button>}
    </div>
    {error && <p role="alert">{error}</p>}
    {!busy && !error && !runs.length && <p>{t("No runs here.","此页暂无运行记录。")}</p>}
    {runs.map(row=><button type="button" className="run-row" key={row.run_id}
      disabled={busy} aria-pressed={view?.run_id===row.run_id} data-run={row.run_id}
      onClick={()=>load(offset,row.run_id)}>
      <strong>{row.title}</strong>
      <span>{labels[row.status] || row.status} · {new Date(row.created_at).toLocaleString()}</span>
    </button>)}
    {view && <section aria-busy={busy}>
      <h3>{labels[view.progress.status] || view.progress.status}</h3>
      <small>Run · {view.run_id}<br/>{t("Revision","修订")} · {view.revision_id}<br/>{t("Caller","调用者")} · {view.actor_id}</small>
      {wait && <p>{labels[wait] || wait}</p>}
      {wait==="missing_fields" && planning?.analysis && <p>{planning.analysis.reason} · {planning.analysis.missing.join(" · ")}</p>}
      {planning?.plan && <ol>{planning.plan.items.map(item=><li key={item.title}>
        <strong>{item.title}</strong>
        <ul>{item.acceptance.map((text,i)=><li key={i}>{text}</li>)}</ul>
        <p>{item.duplicate_reason} {item.duplicate_of && <a href={boardRoute(project,{ticket:item.duplicate_of})}>{t("View match","查看重复项")}</a>}</p>
      </li>)}</ol>}
      {assignment && <p>{assignment.step_id} · {t("Lease expires","领取到期时间")} {new Date(assignment.expires_at).toLocaleString()}</p>}
      {["needs_input","waiting_ai","paused"].includes(view.progress.status) && <>
        <p>{t("Stopping keeps changes already made.","停止后会保留已提交的变更。")}</p>
        <button disabled={busy} onClick={()=>load(offset,view.run_id,true)}>{t("Stop remaining steps","停止剩余步骤")}</button>
      </>}
      <ol className="activity-log">
        {view.events.map(e=><li key={e.seq}>
          {e.step_id && e.step_id+" · "}{labels[e.event] || e.event}
          {e.event==="recompute_required" && <ChangeDetails detail={e.detail}/>}
          {e.effect_id && typeof e.detail==="object" && <>
            <br/><a href={boardRoute(project,{ticket})}>{e.detail.label} · {t("Ticket version","任务版本")} {e.detail.after}</a>
            <br/><small>{t("Receipt","回执")} · {e.effect_id}</small></>}
          <br/><small>{new Date(e.at).toLocaleString()}</small>
        </li>)}
      </ol>
    </section>}
  </details>
}
