import type {ExportPayload} from './export-read.ts';
import {CommandError} from './commands.ts';
const inline=(value:unknown)=>String(value??'').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/[\\`*_{}\[\]()#!|]/g,'\\$&').replace(/[\r\n]/g,' ');
function literal(value:unknown){const text=String(value??'');let length=3;for(const match of text.matchAll(/`+/g))length=Math.max(length,match[0].length+1);const fence='`'.repeat(length);return fence+'\n'+text+'\n'+fence;}
/** Readable project report. The versioned JSON package is the restorable artifact. */
export function projectMarkdown(payload:ExportPayload){
 const p=payload.projects![0],lines=['# '+inline(p.name),'','Project: '+p.id,'','此 Markdown 用于阅读；完整恢复请使用同项目的版本化 JSON。','',literal(p.description),'','## Instructions',''];
 for(const i of payload.instruction_revisions!)lines.push('### Revision '+i.revision+' · '+i.sha256,'',literal(i.body),'','Change note: '+inline(i.change_note),'');
 lines.push('## Tasks','');for(const t of payload.tickets!)lines.push('### '+inline(t.key)+' · '+inline(t.title),'','State: '+t.state+' · Parent: '+(t.parent_ticket_id??'root'),'','Original: /projects/'+p.id+'/tickets/'+t.id,'',literal(t.definition.description),'',...t.definition.acceptance.map((a:any)=>'- '+inline(a.id)+': '+inline(a.text)),'');
 lines.push('## Specs and source originals','');for(const s of payload.specs!)lines.push('### '+inline(s.title),'',literal(s.draft_body));for(const s of payload.spec_import_sources!)lines.push('Source: '+inline(s.label)+' · '+s.id,'',literal(s.body),'');
 lines.push('## Saved decisions and delivery evidence','');for(const d of payload.decisions!)lines.push('Decision '+d.id+' · version '+d.version,'',literal(d.body),'');for(const d of payload.deliveries!)lines.push('Delivery '+d.id+': '+d.status+' · '+d.retry_policy,'');
 lines.push('## Retrospectives and linked proposals','');for(const r of payload.retrospectives!)lines.push('### '+inline(r.title),'',literal(r.body),'',literal(r.receipt),'');for(const c of payload.knowledge_candidates!)lines.push('Proposal '+c.id+' · '+c.state,'',literal(c.body),'');
 lines.push('## References and attachments','');for(const r of payload.references!)lines.push('- '+inline(r.title)+': '+inline(r.locator));for(const a of payload.attachments!)lines.push('- Attachment '+a.id+' · '+a.media_type+' · '+a.byte_length+' bytes · SHA-256 '+a.sha256);
 lines.push('','## 完整原文、证据与不可变历史','所有非二进制逻辑记录均保留在下列附录中。图片仅列清单与校验值；原始图片字节请使用同项目 JSON 包。','');
 for(const [name,values]of Object.entries(payload)){if(name==='attachment_blobs')continue;lines.push('### '+name+' · '+values.length,'',literal(JSON.stringify(values,null,2)),'');}
 const text=lines.join('\n')+'\n';if(Buffer.byteLength(text,'utf8')>10*1024*1024)throw new CommandError(413,'PAYLOAD_TOO_LARGE');return text;
}
