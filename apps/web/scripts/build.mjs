import { cp, mkdir, rm } from 'node:fs/promises';

const source = new URL('../src/', import.meta.url);
const reference = new URL('../../../prototypes/collaboration-hifi/', import.meta.url);
const output = new URL('../dist/', import.meta.url);
await mkdir(output, { recursive: true });
for (const path of ['settings.js','assessment-actions.js','assessment.js','ticket-sessions.js','native-client.js','index.html','app.js','api.js','drafts.js','hierarchy.js','card-editor.js','references.js','candidates.js','retrospectives.js','reference-model.js','document-model.js','document-pages.js','agent-protocol.txt','attention.js','attention-model.js','board-scope.js','board-loading.js','board-view.js','specs.js','identities.js','context.js','tools.js','tool-sync-recovery.js','executions.js','lifecycle.js','polling.js','activity.js','conversation-model.js','conversations.js','decisions.js','completions.js','delivery.js','branching.js','live.css']) {
  await cp(new URL(path, source), new URL(path, output), { recursive: true });
}
await cp(new URL('accessibility.js',source),new URL('accessibility.js',output));
await cp(new URL('styles.css',reference),new URL('styles.css',output));
await mkdir(new URL('assets/',output),{recursive:true});
await cp(new URL('assets/fonts/',reference),new URL('assets/fonts/',output),{recursive:true});
await cp(new URL('assets/',source),new URL('assets/',output),{recursive:true});
for(const path of ['backgrounds.js','background-model.js','recovery.js','recovery-model.js','backup.js','locale.js','locales.js','locale-model.js','locale-controller.js','locale-ui.js'])await cp(new URL(path,source),new URL(path,output));
await cp(new URL('assets/backgrounds/',reference),new URL('assets/backgrounds/',output),{recursive:true});
const {build}=await import('vite');
const {fileURLToPath}=await import('node:url');
await build({configFile:false,publicDir:false,define:{'process.env.NODE_ENV':'"production"'},build:{
 outDir:fileURLToPath(new URL('assets/',output)),emptyOutDir:false,
 lib:{entry:fileURLToPath(new URL('owner-panel.jsx',source)),formats:['es'],fileName:()=> 'owner-panel.js'}
}});
await build({configFile:false,publicDir:false,define:{'process.env.NODE_ENV':'"production"'},build:{
 outDir:fileURLToPath(new URL('assets/',output)),emptyOutDir:false,
 lib:{entry:fileURLToPath(new URL('workspace.tsx',source)),formats:['es'],fileName:()=> 'workspace.js'}
}});
// The desktop package copies dist wholesale. Remove only the three outputs
// that earlier preview builds left there, including on incremental builds.
for(const file of ['calendar.html','calendar.css','assets/calendar.js'])await rm(new URL(file,output),{force:true});
const preview=new URL('../calendar-dist/',import.meta.url);
await mkdir(preview,{recursive:true});
for(const file of ['calendar.html','calendar.css'])await cp(new URL(file,source),new URL(file,preview));
await build({configFile:false,publicDir:false,define:{'process.env.NODE_ENV':'"production"'},build:{
 outDir:fileURLToPath(new URL('assets/',preview)),emptyOutDir:false,
 lib:{entry:fileURLToPath(new URL('calendar.tsx',source)),formats:['es'],fileName:()=> 'calendar.js'}
}});
await import('./pwa.mjs');
console.log('Built production Projects UI with the approved visual system.');
