import {useLayoutEffect,useRef,useState} from 'react';
import {createPortal,flushSync} from 'react-dom';
import {createRoot} from 'react-dom/client';

const labels={instructions:'documents.instructions',specs:'documents.specs',references:'documents.references',tools:'tools.title',
  retrospectives:'documents.retrospectives',experience:'documents.experience'};
type Revision={revision:number;body:string;sha256:string;published_at:string;actor_id:string;import_source_id?:string};
type Props={
  project:{id:string;name:string;key:string;archived:boolean};
  view:{section:keyof typeof labels;html:string;
    candidates?:{report?:{id:string;title:string};sourceRevision?:number;candidate?:{state:string;title:string}};
    publication?:{revision:Revision|null;latest:Revision|null}};
  t:(key:string)=>string;
  formatDate:(date:string,options:object)=>string;
  publicationDiff:(a:string,b:string)=>{removed:string[];added:string[];unchanged:boolean};
};

function Reader({view,t,formatDate,publicationDiff}:Props){
  const revision=view.publication?.revision,latest=view.publication?.latest;
  if(!revision||!latest)return null;
  const current=revision.revision===latest.revision;
  const diff=current?null:publicationDiff(revision.body,latest.body);
  function link(number:number){
    const url=new URL(location.href);
    url.searchParams.set('revision',String(number));
    return url.pathname+url.search;
  }
  return <section className="document-original" data-document-current={current}
    data-document-version={revision.revision} aria-label={t('documents.original')}>
    <div className="row spread">
      <h2>{t(current?'documents.current':'documents.historical')} · v{revision.revision}</h2>
      <nav aria-label={t('documents.history')} className="row">
        {revision.revision>1&&<a href={link(revision.revision-1)}>← v{revision.revision-1}</a>}
        {!current&&<a href={link(latest.revision)}>{t('documents.current')} · v{latest.revision}</a>}
      </nav>
    </div>
    <p>{t('documents.publishedAt')} {formatDate(revision.published_at,{hour:'2-digit',minute:'2-digit'})} · {t('documents.publishedBy')} {revision.actor_id}</p>
    <p className="document-hash">SHA-256 {revision.sha256}</p>
    {revision.import_source_id&&<p>{t('documents.importIdentity')} {revision.import_source_id} {t('documents.importCaution')}</p>}
    {diff&&<details open className="document-diff">
      <summary>{t('document.compare')} · v{revision.revision} → v{latest.revision}</summary>
      {diff.unchanged?<p>{t('document.same')}</p>:<pre className="comparison-body">
        <del>{diff.removed.map(line=>'− '+line).join('\n')}</del>
        <ins>{diff.added.map(line=>'+ '+line).join('\n')}</ins>
      </pre>}
    </details>}
    <pre className="published-body">{revision.body}</pre>
  </section>;
}

// Keep production editor controls attached to their existing delegated handlers.
// Only trusted application templates enter this adapter. Document bodies stay text.
function preparePanel({view,project}:Props){
  const template=document.createElement('template');
  template.innerHTML=view.html;
  const panel=template.content.querySelector<HTMLElement>('.document-page,.references-page,[data-tools-panel],.retrospectives-page,.candidates-page');
  if(!panel)throw Error('INVALID_CONTEXT_PANEL');
  const slot=document.createElement('div');
  if(view.publication?.revision){
    const original=panel.querySelector('.document-original');
    if(!original)throw Error('MISSING_PUBLISHED_ORIGINAL');
    original.replaceWith(slot);
  }
  if(project.archived)panel.querySelector('[data-spec=instruction-edit]')?.remove();
  const history=panel.querySelector('.document-history');
  if(history){
    const input=document.createElement('input');
    input.type='hidden';input.name='workspace';input.value='react';
    history.append(input);
  }
  for(const a of panel.querySelectorAll<HTMLAnchorElement>('a[href]')){
    const url=new URL(a.getAttribute('href')!,location.href);
    if(url.origin===location.origin&&url.pathname==='/projects/'+project.id&&
        Object.hasOwn(labels,url.searchParams.get('section')??'')){
      url.searchParams.set('workspace','react');
      a.href=url.pathname+url.search;
    }
  }
  return {panel,slot};
}

function Context(props:Props){
  const {project,view,t}=props;
  const [{panel,slot}]=useState(()=>preparePanel(props));
  const host=useRef<HTMLDivElement>(null);
  useLayoutEffect(()=>{host.current!.replaceChildren(panel);},[panel]);
  const path='/projects/'+project.id+'?workspace=react';
  return <section className="react-workspace wc" aria-labelledby="workspace-title">
    <header className="wb-head">
      <nav aria-label={t('a11y.projectBreadcrumb')}>
        <a href={path}>← {project.name}</a><span>{project.key}</span>
      </nav>
      <div className="wb-line">
        <h1 id="workspace-title" tabIndex={-1}>{t(labels[view.section])}</h1>
        <nav aria-label={t('a11y.projectLinks')}>
          {Object.entries(labels).map(([section,key])=>
            <a key={section} aria-current={section===view.section?'page':undefined}
              href={path+'&section='+section}>{t(key)}</a>)}
        </nav>
      </div>
    </header>
    {view.candidates?.report&&<section className="wc-source">
      <a href={path+'&section=retrospectives&retro='+view.candidates.report.id}>
        {t('documents.retrospectives')} · {view.candidates.report.title} · v{view.candidates.sourceRevision}
      </a>
      {view.candidates.candidate&&<span> → {view.candidates.candidate.title} · {t('candidate.states.'+view.candidates.candidate.state)}</span>}
    </section>}
    <div data-context-panel="" ref={host}/>
    {view.publication?.revision&&createPortal(<Reader {...props}/>,slot)}
  </section>;
}

export function mountContext(host:HTMLElement,props:Props){
  const root=createRoot(host);
  const render=()=>root.render(<Context {...props}/>);
  flushSync(render);
  return {section:props.view.section,render,unmount:()=>root.unmount()};
}
