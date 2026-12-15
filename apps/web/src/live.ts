// The session proxy exposes two opaque cursors only. Reconcile over HTTP.
export type Cursors = {board: string; notices: string};
export function followChanges(current: {current?: Cursors}, update:(previous:Cursors, next:Cursors)=>void){
  const controller = new AbortController();
  const {signal} = controller;
  let timer:number|undefined;
  async function poll(){
    if(signal.aborted)return;
    let delay=5000;
    try{
      if(document.hidden)return;
      const prev=current.current;
      const response=await fetch("/app/messenger/changes",{
        signal,cache:"no-store",redirect:"error",
        headers:{"X-Messenger-Cursor":prev ? prev.board+prev.notices : ""}
      });
      if(!response.ok) return;
      const next:Cursors=await response.json();
      if(signal.aborted||!(/^[a-f0-9]{64}$/.test(next.board+next.notices)))return;
      current.current=next;
      delay=150;
      if(prev && (prev.board!==next.board||prev.notices!==next.notices))update(prev,next);
    }catch{ /* Existing periodic snapshots continue during outages. */ }
    finally{if(!signal.aborted)timer=window.setTimeout(poll,delay);}
  }
  void poll();
  return ()=>{controller.abort();window.clearTimeout(timer)};
}
