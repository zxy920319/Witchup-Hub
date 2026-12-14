"""Validate a standalone design package. No network or project mutation."""
from pathlib import Path
import hashlib
import json
import re
import sys

from build_docs import package_files

ROOT = Path(__file__).resolve().parents[1]
errors=[]
def check(ok, message):
    if not ok: errors.append(message)
def load(name):
    return json.loads((ROOT/name).read_text(encoding='utf-8'))

markdown=[p for p in package_files() if p.suffix == '.md']
for path in markdown:
    text=path.read_text(encoding='utf-8')
    check(text.count('```')%2==0, 'Unbalanced code fence: '+str(path.relative_to(ROOT)))
    for link in re.findall(r'\]\(([^)]+)\)',text):
        if re.match(r'[a-zA-Z][a-zA-Z0-9+.-]*:|#',link):continue
        target=(path.parent/link.split('#')[0]).resolve()
        check(target.is_relative_to(ROOT) and target.is_file(), 'Broken/escaping link: '+str(path.relative_to(ROOT))+' -> '+link)

prd=(ROOT/'docs/01-prd.md').read_text(encoding='utf-8')
acceptance=(ROOT/'docs/08-acceptance.md').read_text(encoding='utf-8')
requirements=set(re.findall(r'^- (FR-\d{3})：',prd,re.M))
check(len(re.findall(r'^- (FR-\d{3})：',prd,re.M))==len(requirements),'Duplicate requirement definitions')
traced=set(re.findall(r'FR-\d{3}',acceptance))
check(not requirements-traced,'Untraced requirements: '+str(sorted(requirements-traced)))
check(not traced-requirements,'Unknown requirements: '+str(sorted(traced-requirements)))
at=set(re.findall(r'^\| (AT-\d{3}) ',acceptance,re.M))
check(len(re.findall(r'^\| (AT-\d{3}) ',acceptance,re.M))==len(at),'Duplicate acceptance definitions')
tickets=load('contracts/implementation-tickets.json')['tickets']
byid={t['id']:t for t in tickets}
check(len(byid)==len(tickets),'Duplicate implementation ticket IDs')
check(set(byid)=={f'DEV-{n:02}' for n in range(1,len(tickets)+1)},'Unexpected implementation ticket numbering')
for ticket in tickets:
    check((ROOT/ticket['file']).is_file(),'Missing ticket file '+ticket['id'])
    check(set(ticket['depends_on'])<=set(byid),'Unknown dependency '+ticket['id'])
    check(set(ticket['requirements'])<=requirements,'Unknown FR in '+ticket['id'])
    check(set(ticket['acceptance_tests'])<=at,'Unknown AT in '+ticket['id'])
    check(ticket.get('state') in {'ready','planned','in_progress','blocked','draft','done'},'Unknown ticket state '+ticket['id'])
    if ticket.get('state')=='in_progress':
        progress=ticket.get('implementation_progress',{})
        check(all(progress.get(key) for key in ('updated_at','phase','summary','evidence_locations','remaining')), 'In-progress ticket missing actual progress/evidence/open gates '+ticket['id'])
    if ticket.get('state')=='ready':
        check(all(byid.get(dep,{}).get('state')=='done' for dep in ticket['depends_on']),'Ready ticket has unfinished dependencies '+ticket['id'])
    for field in ('depends_on','requirements','acceptance_tests'):
        check(len(ticket[field])==len(set(ticket[field])),'Duplicate '+field+' in '+ticket['id'])
    path=ROOT/ticket['file']
    if path.is_file():
        body=path.read_text(encoding='utf-8')
        check(body.splitlines()[0].strip()=='# '+ticket['id']+' '+ticket['title'],'Ticket title mismatch '+ticket['id'])
        state=re.search(r'^状态：([^。\n]+)',body,re.M)
        check(state is not None and state.group(1)==ticket['state'],'Ticket state mismatch '+ticket['id'])
        for label,field,pattern in (('依赖','depends_on',r'DEV-\d{2}'),('需求','requirements',r'FR-\d{3}'),('验收','acceptance_tests',r'AT-\d{3}')):
            line=re.search(r'^'+label+r'：([^\n]*)',body,re.M)
            check(line is not None,'Missing ticket '+label+' metadata '+ticket['id'])
            if line:
                check(set(re.findall(pattern,line.group(1)))==set(ticket[field]),'Ticket '+label+' mismatch '+ticket['id'])
assigned_fr={rid for ticket in tickets for rid in ticket['requirements']}
assigned_at={aid for ticket in tickets for aid in ticket['acceptance_tests']}
check(requirements<=assigned_fr,'Requirements without implementation ticket: '+str(sorted(requirements-assigned_fr)))
check(at<=assigned_at,'Acceptance cases without implementation ticket: '+str(sorted(at-assigned_at)))
implementation=[t for t in tickets if t.get('kind')!='documentation']
implementation_fr={rid for ticket in implementation for rid in ticket['requirements']}
implementation_at={aid for ticket in implementation for aid in ticket['acceptance_tests']}
check(requirements<=implementation_fr,'Requirements assigned only to documentation: '+str(sorted(requirements-implementation_fr)))
check(at<=implementation_at,'Acceptance cases assigned only to documentation: '+str(sorted(at-implementation_at)))
roadmap=(ROOT/'docs/09-roadmap.md').read_text(encoding='utf-8')
roadmap_rows=re.findall(r'^\| \[(DEV-\d{2})\]\(tickets/(dev-\d{2}\.md)\) \| ([^|]+) \| ([^|]+) \| ([^|]+) \|$',roadmap,re.M)
check(len(roadmap_rows)==len(tickets),'Roadmap ticket inventory mismatch')
for tid,file,title,deps,cases in roadmap_rows:
    ticket=byid.get(tid)
    if ticket:
        check(file==Path(ticket['file']).name and title.strip()==ticket['title'],'Roadmap title/file mismatch '+tid)
        check(set(re.findall(r'DEV-\d{2}',deps))==set(ticket['depends_on']),'Roadmap dependencies mismatch '+tid)
        check(set(re.findall(r'AT-\d{3}',cases))==set(ticket['acceptance_tests']),'Roadmap acceptance mismatch '+tid)
ticket_files={p.relative_to(ROOT).as_posix() for p in (ROOT/'docs/tickets').glob('dev-*.md')}
check(ticket_files=={t['file'] for t in tickets},'Ticket file inventory mismatch')
visiting=set();visited=set()
def visit(tid):
    if tid in visiting:errors.append('Ticket dependency cycle at '+tid);return
    if tid in visited:return
    visiting.add(tid)
    for dep in byid[tid]['depends_on']:
        if dep in byid:visit(dep)
    visiting.remove(tid);visited.add(tid)
for tid in byid:visit(tid)

contract=load('contracts/openapi.json')
check(contract.get('openapi')=='3.1.0','Unexpected OpenAPI version')
api=(ROOT/'docs/05-api-contract.md').read_text(encoding='utf-8')
prose_routes=set(re.findall(r'^\| (GET|POST|PATCH|DELETE) (\S+) \|',api,re.M))
machine_routes={(method.upper(),path) for path,methods in contract['paths'].items() for method in methods}
check(prose_routes==machine_routes,'API route mismatch: '+str(sorted(prose_routes^machine_routes)))
ops=[]
for path,methods in contract['paths'].items():
    for method,op in methods.items():
        ops.append(op['operationId'])
        check(bool(op.get('responses')),'No response '+method+' '+path)
        declared={p.get('name') for p in op.get('parameters',[]) if p.get('in')=='path'}
        check(declared==set(re.findall(r'\{([^}]+)\}',path)),'Path parameter mismatch '+path)
check(len(ops)==len(set(ops)),'Duplicate operationId')
def walk_refs(value):
    if isinstance(value,dict):
        if '$ref' in value:
            link=value['$ref']
            check(link.startswith('#/'),'Unexpected external JSON reference '+link)
            if link.startswith('#/'):
                item=contract
                try:
                    for part in link[2:].split('/'):item=item[part.replace('~1','/').replace('~0','~')]
                except (KeyError,TypeError):errors.append('Broken JSON ref '+link)
        for x in value.values():walk_refs(x)
    elif isinstance(value,list):
        for x in value:walk_refs(x)
walk_refs(contract)

sample=load('examples/sample-context.json')['data']
raw=json.dumps(sample['content'],ensure_ascii=False,sort_keys=True,separators=(',',':')).encode('utf-8')
check(hashlib.sha256(raw).hexdigest()==sample['snapshot_sha256'],'Context sample hash mismatch')
instruction=sample['content']['instruction']
check(hashlib.sha256(instruction['body'].encode('utf-8')).hexdigest()==instruction['sha256'],'Instruction sample hash mismatch')
check('content' in sample and 'etag' in sample['ticket'],'Context sample envelope mismatch')

manifest_path=ROOT/'package-manifest.json'
if manifest_path.exists():
    manifest=load('package-manifest.json')
    records=manifest['files']
    listed={record['file'] for record in records}
    actual={p.relative_to(ROOT).as_posix() for p in package_files() if p.name!='package-manifest.json'}
    check(len(listed)==len(records),'Duplicate manifest entries')
    check(listed==actual,'Manifest coverage mismatch: '+str(sorted(listed^actual)))
    check(manifest.get('counts')=={'requirements':len(requirements),'acceptance_cases':len(at),'implementation_tickets':len(tickets),'api_operations':len(machine_routes)},'Manifest counts mismatch')
    for record in records:
        p=ROOT/record['file']
        check(p.is_file(),'Missing manifest file '+record['file'])
        if p.is_file():
            check(len(p.read_bytes())==record['bytes'],'Manifest byte count mismatch '+record['file'])
            check(hashlib.sha256(p.read_bytes()).hexdigest()==record['sha256'],'Changed manifest file '+record['file'])
else:
    errors.append('Missing package-manifest.json')

report={'status':'passed' if not errors else 'failed','markdown_files':len(markdown),'requirements':len(requirements),'acceptance_cases':len(at),'implementation_tickets':len(tickets),'api_operations':len(machine_routes),'errors':errors,'scope':'Documentation structure and references only; not application or full OpenAPI validation'}
print(json.dumps(report,ensure_ascii=False,indent=2))
sys.exit(1 if errors else 0)
