import { useState, useEffect, useRef } from "react";
import { t } from "./pwa-language";
import { mountCentre } from "./centre.js";
import "./centre.css";
import {followChanges} from "./live";

export function Inbox({csrf}:{csrf:string}) {
  const ref = useRef<HTMLDivElement>(null);
  const [count, setCount] = useState<number>();
  const [available, setAvailable] = useState(true);
  useEffect(() => {
    const controller = new AbortController();
    const centre = mountCentre(ref.current!, async (name, body) => {
      const res = await fetch("/app/messenger/" + name, {
        signal: controller.signal, cache: "no-store", redirect: "error",
        ...(body ? {method:"POST", headers:{"Content-Type":"application/json","X-CSRF-Token":csrf},body:JSON.stringify(body)} : {})
      });
      if (!res.ok) {
        if (res.status===404 || res.status===503) setAvailable(false);
        throw Error();
      }
      return res.json();
    }, n=>{setAvailable(true); setCount(n);});
    const stop=followChanges({},(old,next)=>{if(old.notices!==next.notices)void centre.refresh()});
    return () => { stop(); controller.abort(); centre.destroy(); };
  },[csrf]);
  return <details className="wh-inbox" hidden={!available}>
    <summary>{t("Notifications","通知")}{count ? " · "+count : ""}</summary>
    <div ref={ref} />
  </details>;
}
