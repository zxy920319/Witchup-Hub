#!/usr/bin/env node
import {ensureService} from '@witchup/native-runtime/service';
import {flushReports} from './outbox.ts';
import {resolve} from 'node:path';
import {dataDirectory,agentDirectory} from '@witchup/native-runtime/paths';
import {pathToFileURL} from 'node:url';
import {useProfile,readGlobalProfile} from './profile.ts';
import {runCommand} from './commands.ts';
import {ProtocolError} from './protocol.ts';
import {IdentityError,localSessionKey,codexSessionContext,resolveBridge} from './bridge.ts';

export async function readCredential(input=process.stdin,output=process.stderr):Promise<string> {
  if(!input.isTTY||!output.isTTY)throw Error('INTERACTIVE_LOGIN_REQUIRED');
  output.write('Local AI credential (hidden, configure once): ');
  return new Promise((resolve,reject) => {
    let value='';
    const finish=(error?:Error) => {
      input.setRawMode(false);input.pause();input.off('data',onData);output.write('\n');
      if(error)reject(error);else resolve(value);
    };
    const onData=(buffer:Buffer) => {
      for(const char of buffer.toString('utf8')) {
        if(char==='\u0003'){finish(Error('LOGIN_CANCELLED'));return;}
        if(char==='\r'||char==='\n'){finish();return;}
        if(char==='\u007f'||char==='\b')value=value.slice(0,-1);
        else value+=char;
        if(value.length>256){finish(Error('INVALID_CREDENTIAL'));return;}
      }
    };
    input.setRawMode(true);input.on('data',onData);input.resume();
  });
}

export async function main(argv:string[]):Promise<number> {
  try {
    const automatic=argv[0]!=='--profile';if(automatic)argv=['--profile','codex',...argv];
    if(argv.length<3||argv[0]!=='--profile'||!['login','status','context','claim','start','progress','complete','block','ack','resume','instruction-ack','retry','ticket','ticket-update','integration','integration-prepare','integration-verify','integration-revoke','pull-requests','pr-update','manage','projects','tickets','owner-decision','owner-complete','retry-acceptance','assessment','assessment-report','outbox','outbox-resolve','release'].includes(argv[2]!))throw Error('USAGE_ACB_PROFILE_NAME_LOGIN_OR_STATUS');
    if(automatic&&argv[2]==='login')throw Error('CONNECT_IN_WITCHUP_SETTINGS');
    const projectCommand=['tickets','instruction-ack','manage'].includes(argv[2]!);
    const native=automatic&&!['status','projects'].includes(argv[2]!)?codexSessionContext(process.env,process.cwd()):undefined;
    const targetKind=['progress','complete','block','ack','resume','release'].includes(argv[2]!)?'execution':'ticket';
    const options={allowOffline:automatic&&['progress','block','complete','assessment-report','outbox','outbox-resolve'].includes(argv[2]!),...(native?{native,sessionKey:native.sessionKey,...(argv[3]&&!projectCommand?{target:{kind:targetKind as 'ticket'|'execution',id:argv[3]}}:{})}:{}),directory:agentDirectory(process.env),dataDirectory:dataDirectory(process.env),...(!native?{sessionKey:localSessionKey(process.env)}:{}),...(projectCommand&&argv[3]?{projectId:argv[3]}:!automatic&&process.env.WITCHUP_PROJECT?{projectId:process.env.WITCHUP_PROJECT}:{})};
    if(automatic){try{const origin=await ensureService({dataDirectory:options.dataDirectory,resolveBridge});Object.assign(options,{resolveBridge:()=>origin});}catch(error){if(!options.allowOffline)throw error;Object.assign(options,{resolveBridge:()=>{throw error;}});}}
    if(automatic&&['projects','status'].includes(argv[2]!)){if(argv.length!==3)throw Error('INVALID_ARGUMENTS');const projects=await readGlobalProfile(options,'codex','/projects?limit=100');process.stdout.write(JSON.stringify(argv[2]==='status'?{connected:true,projects}:projects)+'\n');return 0;}
    if(automatic&&argv[2]==='login')throw Error('CONNECT_IN_WITCHUP_SETTINGS');
    const basic=argv[2]==='login'||argv[2]==='status';
    if(basic&&argv.length!==3)throw Error('INVALID_ARGUMENTS');
    const identity=basic?await useProfile(options,argv[1]!,argv[2]==='login'?await readCredential():undefined):await useProfile(options,argv[1]!,undefined,async access=>{if(automatic&&!access.offline&&!['outbox','outbox-resolve'].includes(argv[2]!)){const flushed=await flushReports(access);if(flushed.needsReview)process.stderr.write('QUEUED_REPORTS_REQUIRE_REVIEW: use outbox <TICKET_UUID>, then outbox-resolve <TICKET_UUID> --from-file <REVIEW_JSON>\n');}return runCommand(access,argv.slice(2));});
    process.stdout.write(JSON.stringify(identity)+'\n');return 0;
  } catch(error) {
    const systemCode=error instanceof Error&&'code' in error&&typeof error.code==='string'?error.code:'';
    const storageErrors:Record<string,string>={EACCES:'PROFILE_STORAGE_DENIED',EPERM:'PROFILE_STORAGE_DENIED',EROFS:'PROFILE_STORAGE_DENIED',ENOSPC:'PROFILE_STORAGE_FULL',ENOTDIR:'PROFILE_STORAGE_UNAVAILABLE',EEXIST:'PROFILE_STORAGE_UNAVAILABLE',ENOENT:'PROFILE_STORAGE_UNAVAILABLE',EIO:'PROFILE_STORAGE_UNAVAILABLE'};
    const storageCode=['login','status'].includes(argv[2]??'')&&Object.hasOwn(storageErrors,systemCode)?storageErrors[systemCode]:undefined;
    const code=storageCode??(error instanceof Error&&/^[A-Z_]{1,80}$/.test(error.message)?error.message:'CLI_UNAVAILABLE');
    process.stdout.write(JSON.stringify({code,status:error instanceof IdentityError||error instanceof ProtocolError?error.status:0,request_id:error instanceof ProtocolError?error.requestId:null})+'\n');
    process.stderr.write(code+'\n');return 1;
  }
}
if(process.argv[1]&&import.meta.url===pathToFileURL(resolve(process.argv[1])).href)process.exitCode=await main(process.argv.slice(2));
