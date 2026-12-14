import {validBranch} from './branch-target.ts';
import {CommandError} from './commands.ts';

export type Repository={merge_method?:'merge'|'squash'|'rebase';id?:string;canonical_url:string;integration_branch:string;aliases?:string[];provider_repo_id?:string|null};
export function validateRepository(value:Repository){
  const invalid=()=>{throw new CommandError(422,'VALIDATION_FAILED',{field:'repository'});};
  if(!validBranch(value.integration_branch))invalid();
  for(const address of [value.canonical_url,...value.aliases??[]]){
    if(!address||address.length>2048||address.trim()!==address)invalid();
    let url:URL;
    try{url=new URL(address);}catch{
      if(/^[a-zA-Z0-9._-]+@[^:\s/]+:[^\s?#]+$/.test(address))continue;
      invalid();return;
    }
    if(!['https:','http:','ssh:','git:','file:'].includes(url.protocol)||url.password||(['https:','http:'].includes(url.protocol)&&url.username)||url.search||url.hash)invalid();
  }
}
/** Old development records must not disclose URL-embedded credentials on reads. */
export function repositoryView(value:Repository):Repository{
  const redact=(address:string)=>{
    try{
      const url=new URL(address),http=['https:','http:'].includes(url.protocol);
      if(!url.password&&!(http&&url.username)&&!url.search&&!url.hash)return address;
      url.password='';if(http)url.username='';url.search='';url.hash='';return url.toString();
    }catch{return address.replace(/^(https?:\/\/)[^/@]*@/i,'$1').split(/[?#]/)[0]!;}
  };
  return {...value,canonical_url:redact(value.canonical_url),...(value.aliases?{aliases:value.aliases.map(redact)}:{})};
}

export const repositoryMeaning=(value:Repository|null)=>value?{id:value.id??null,canonical_url:value.canonical_url,integration_branch:value.integration_branch,provider_repo_id:value.provider_repo_id??null,merge_method:value.merge_method??'merge',aliases:[...new Set(value.aliases??[])].sort()}:null;
