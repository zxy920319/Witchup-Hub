import {createRoot} from 'react-dom/client';
import {flushSync} from 'react-dom';
import {QueryClient} from '@tanstack/react-query';
import type {paths} from '../dist/contracts';

type ProjectRoute = paths['/projects/{project_id}']['get'];
type ResponseBody = ProjectRoute['responses'][200]['content']['application/json'];
type Project = ResponseBody['data'];
type Translate = (key: string) => string;
type Transport = {read(path: string): Promise<{data:unknown}>};

const stages = ['todo','in_progress','done'] as const;

async function readProject(api: Transport, id: ProjectRoute['parameters']['path']['project_id']): Promise<Project> {
  const {data} = await api.read('/projects/'+encodeURIComponent(id));
  const project = data as Partial<Project> | null;
  if (project?.id !== id || typeof project.name !== 'string' || typeof project.key !== 'string' ||
      typeof project.description !== 'string' || !project.background ||
      !stages.every(stage => Number.isSafeInteger(project.counts?.[stage]) && project.counts![stage] >= 0)) {
    throw new Error('INVALID_PROJECT');
  }
  return project as Project;
}

export async function fetchWorkspace(api: Transport, id: string) {
  // Scope cached project data to this navigation and the authenticated transport.
  const client = new QueryClient();
  try {
    return await client.fetchQuery({queryKey:['project',id],queryFn:()=>readProject(api,id),retry:false});
  } finally {
    client.clear();
  }
}

function Workspace({project,t}: {project:Project;t:Translate}) {
  const path = '/projects/'+encodeURIComponent(project.id);
  return <section className="react-workspace" aria-labelledby="workspace-title">
    <article>
      <nav aria-label={t('app.navigation')}>
        <a href="/">{t('project.all')}</a><span aria-hidden="true">/</span><strong>{project.key}</strong>
      </nav>
      <h1 id="workspace-title" tabIndex={-1}>{project.name}</h1>
      {project.description && <p dir="auto">{project.description}</p>}
      <dl>{stages.map(stage=><div key={stage} data-stage={stage}>
        <dt>{t('state.'+stage)}</dt><dd>{project.counts[stage]}</dd>
      </div>)}</dl>
      <nav aria-label={t('app.workspace')}>
        <a className="workspace-primary" href={path}>{t('documents.board')} <span aria-hidden="true">→</span></a>
        <a href={path+'?section=specs'}>{t('documents.specs')}</a>
        <a href={path+'?section=retrospectives'}>{t('documents.retrospectives')}</a>
        <a href={path+'?section=settings'}>{t('project.settings')}</a>
      </nav>
    </article>
  </section>;
}

export function mountWorkspace(host:HTMLElement, project:Project, t:Translate) {
  const root=createRoot(host);
  const render=()=>root.render(<Workspace project={project} t={t}/>);
  flushSync(render);
  return {render,unmount:()=>root.unmount()};
}
