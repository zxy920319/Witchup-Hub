import {readFile,readdir} from 'node:fs/promises';
import {pathToFileURL} from 'node:url';
import {resolve} from 'node:path';
import {catalogs as applicationCatalogs} from '../../apps/web/src/locales.js';
const placeholders=value=>[...new Set([...value.matchAll(/\{([A-Za-z0-9_]+)\}/g)].map(m=>m[1]))].sort().join(',');
export function checkLocaleCoverage({catalogs,sources,exclusions=[]}){
 const errors=[],keys=new Set([...Object.keys(catalogs['zh-CN']??{}),...Object.keys(catalogs.en??{})]),references=new Set();
 for(const key of keys){for(const locale of ['zh-CN','en'])if(!Object.hasOwn(catalogs[locale]??{},key)||typeof catalogs[locale][key]!=='string'||!catalogs[locale][key].trim())errors.push('missing '+locale+' '+key);if(typeof catalogs.en?.[key]==='string'&&typeof catalogs['zh-CN']?.[key]==='string'&&placeholders(catalogs.en[key])!==placeholders(catalogs['zh-CN'][key]))errors.push('placeholder mismatch '+key);}
 for(const [file,source]of Object.entries(sources)){
  let owned=source;
  for(const entry of exclusions.filter(e=>e.file===file)){if(!entry.reason)errors.push('undocumented exclusion '+file);owned=owned.replaceAll(entry.literal,'');if(entry.literal.startsWith("'")&&entry.literal.endsWith("'"))owned=owned.replaceAll(JSON.stringify(entry.literal.slice(1,-1)),'');}
  if(file.endsWith('.js'))for(const match of owned.matchAll(/(['"])([A-Za-z][\w-]*(?:\.[\w-]+)+)\1/g))references.add(match[2]);
  if(/[\p{Script=Han}]/u.test(owned))errors.push('hardcoded interface or undocumented source literal '+file+': '+owned.match(/[\p{Script=Han}][^\n]{0,80}/u)[0]);
 }
 for(const key of references)for(const locale of ['zh-CN','en'])if(!Object.hasOwn(catalogs[locale]??{},key))errors.push('unresolved '+locale+' '+key);
 return {errors:[...new Set(errors)],catalog_keys:keys.size,referenced_keys:references.size,source_files:Object.keys(sources).length};
}
const events=['project.updated','ticket.created','ticket.updated','node.created','node.updated','instruction.created','instruction.updated','instruction.published','instruction.acknowledged','spec.created','spec.updated','spec.published','spec.source_imported','execution.started','execution.updated','execution.progress_reported','execution.context_acknowledged','parent.closed','delivery.owner_confirmed','delivery.reported','session.created','tools.manifest_published'];
export const sourceExclusions=[
 {file:'owner-recovery.js',literal:'"owner.completed"',reason:'Stable owner audit event used only for response reconciliation'},
 {file:'accessibility.js',literal:"'form.board-filters'",reason:'Stable unapplied-filter form selector, not a translation key'},
 ...events.map(value=>({file:'activity.js',literal:"'"+value+"'",reason:'Stable protocol event type, not a label'})),
 ...['instruction.published','tools.manifest_published','spec.published'].map(value=>({file:'context.js',literal:"'"+value+"'",reason:'Stable protocol event type'})),
 ...['a.skip','result.body','definition.description','definition.acceptance'].map(value=>({file:'app.js',literal:"'"+value+"'",reason:value==='a.skip'?'Stable CSS selector':'Canonical API validation field path'})),
 {file:'api.js',literal:"'auth.openai.com'",reason:'Fixed authorized authentication host'},
 {file:'recovery-model.js',literal:"'recovery.json'",reason:'Canonical fallback file name, not a UI sentence'},
 {file:'specs.js',literal:"'粘贴文本'",reason:'Canonical stored source provenance; locale must not rewrite it'},
 {file:'locale-ui.js',literal:'>中文</option>',reason:'Language self-name, intentionally the same in both locales'},
 {file:'recovery.js',literal:'"恢复会停用会话与活跃执行，保留历史作者；不会自动发送或重放任何 AI 请求。"',reason:'Exact system-generated import warning lookup key, mapped to explicit UI keys'},
 {file:'recovery.js',literal:'"仅恢复到空工作空间；完整图片已在本机解码核对。"',reason:'Exact system-generated import warning lookup key, mapped to explicit UI keys'}
];
// Static shell precedes authenticated preference loading. These exact fallback nodes are
// replaced by paintChrome/home, except explicitly bilingual opening/noscript guidance.
const chromeFallbacks=['项目 · witchup','跳到工作区','工作空间','返回所有项目','witchup','个人工作空间','个人空间','项目导航','所有项目','私有工作空间','本机工作空间','退出会话','保存在本机 · 由你决定下一步','正在打开工作空间… / Opening workspace…','工作台需要 JavaScript 才能安全提交项目。请启用后重新打开；未提交任何改动。 / JavaScript is required to safely submit projects. Enable it and reopen the workbench. No changes were submitted.'];
export async function auditApplicationLocales(){
 const root=new URL('../../apps/web/src/',import.meta.url),sources={};for(const file of await readdir(root))if((file.endsWith('.js')&&file!=='locales.js')||file==='index.html')sources[file]=await readFile(new URL(file,root),'utf8');
 const exclusions=[...sourceExclusions,...chromeFallbacks.sort((a,b)=>b.length-a.length).map(literal=>({file:'index.html',literal,reason:'Explicit static fallback inventory; chrome localized by owner preference after initialization, startup/noscript bilingual'}))];
 return {...checkLocaleCoverage({catalogs:applicationCatalogs,sources,exclusions}),scope:'Explicit web UI dictionaries, literal dynamic references and owned source/fallback inventory; not runtime authored content, native OS dialogs or live provider acceptance'};
}
if(process.argv[1]&&pathToFileURL(resolve(process.argv[1])).href===import.meta.url){const result=await auditApplicationLocales();console.log(JSON.stringify(result,null,2));if(result.errors.length)process.exitCode=1;}
