import {test} from 'node:test';
import assert from 'node:assert/strict';
import {mkdtempSync,mkdirSync,writeFileSync,readFileSync,rmSync,existsSync} from 'node:fs';
import {rm} from 'node:fs/promises';
import {join,resolve} from 'node:path';
import {tmpdir} from 'node:os';
import {createHash} from 'node:crypto';
import {execFileSync} from 'node:child_process';

const shell=join(process.env.SystemRoot??'C:\\Windows','System32','WindowsPowerShell','v1.0','powershell.exe');
test('installer owns a quiet login entry, preserves disabled startup and user modifications, and keeps data',{skip:process.platform!=='win32',timeout:60000},async t=>{
 const scratch=mkdtempSync(join(tmpdir(),'witchup-background-install-')),source=join(scratch,'source'),root=join(scratch,'installed'),data=join(scratch,'data');mkdirSync(source);mkdirSync(data);writeFileSync(join(data,'.acb-data'),'AI-Collaboration-Board local data\n');writeFileSync(join(data,'keep.txt'),'user data');
 const names=['Manage.ps1','Launch.cmd','Rollback.cmd','Uninstall.cmd','Uninstall-And-Delete-Data.cmd','CLI.ps1','Startup.ps1'];
 for(const name of names){const {copyFileSync}=await import('node:fs');copyFileSync(new URL('../packaging/'+name,import.meta.url),join(source,name));}
 const manifest=version=>writeFileSync(join(source,'package-manifest.json'),JSON.stringify({platform:'win32',arch:'x64',version,files:names.map(path=>({path,sha256:createHash('sha256').update(readFileSync(join(source,path))).digest('hex')}))}));
 const run=(action,...args)=>execFileSync(shell,['-NoProfile','-NonInteractive','-ExecutionPolicy','Bypass','-File',join(source,'Manage.ps1'),'-Action',action,'-Root',root,'-DataDirectory',data,'-NoLaunch',...args],{windowsHide:true,encoding:'utf8',stdio:'pipe'});
 const status=()=>JSON.parse(run('startup-status'));
 t.after(()=>{try{run('uninstall');}catch{}assert.ok(resolve(root).startsWith(resolve(scratch)));rmSync(scratch,{recursive:true,force:true});});
 manifest('0.1.0-first');run('install');assert.equal(status().enabled,true);const {createStartupNative}=await import('../../../packages/native-runtime/startup.mjs');const native=createStartupNative({root});assert.equal(native.getStatus().enabled,true);native.setEnabled(false,native.getStatus().etag);assert.equal(native.getStatus().enabled,false);native.setEnabled(true,native.getStatus().etag);assert.ok(existsSync(join(root,'CLI.ps1')));assert.ok(existsSync(join(data,'service.json')));assert.ok(readFileSync(join(root,'Background.vbs'),'utf16le').includes('-AutoStart'));
 run('startup-disable');assert.equal(status().enabled,false);manifest('0.1.0-second');run('install');assert.equal(status().enabled,false);assert.equal(JSON.parse(readFileSync(join(root,'installation.json'),'utf8')).data_directory,data);
 run('startup-enable');assert.equal(status().enabled,true);run('uninstall');assert.equal(readFileSync(join(data,'keep.txt'),'utf8'),'user data');
 run('install');writeFileSync(join(root,'Background.vbs'),'user changed script');run('install');assert.equal(readFileSync(join(root,'Background.vbs'),'utf8'),'user changed script');assert.equal(status().managed,false);
 run('uninstall');assert.equal(readFileSync(join(root,'Background.vbs'),'utf8'),'user changed script');run('uninstall');assert.equal(readFileSync(join(root,'Background.vbs'),'utf8'),'user changed script');
 // The test-created registration is now user-owned; explicitly remove only its known test name.
 const name='Witchup-'+createHash('sha256').update(root.toLowerCase()).digest('hex').slice(0,12);execFileSync(shell,['-NoProfile','-Command',"$i=[Console]::In.ReadToEnd()|ConvertFrom-Json;$k=[Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Software\\Microsoft\\Windows\\CurrentVersion\\Run',$true);try{$k.DeleteValue($i.name,$false)}finally{$k.Dispose()}"],{input:JSON.stringify({name}),windowsHide:true,stdio:'pipe'});
});

test('installed CLI wrapper resolves the current version and preserves native context and literal arguments',{skip:process.platform!=='win32'},async t=>{
 const {copyFileSync}=await import('node:fs');const root=mkdtempSync(join(tmpdir(),'witchup-cli-wrapper-'));
 // Windows can briefly retain the copied node.exe after the wrapper exits.
 t.after(()=>rm(root,{recursive:true,force:true,maxRetries:5,retryDelay:100}));
 copyFileSync(new URL('../packaging/CLI.ps1',import.meta.url),join(root,'CLI.ps1'));writeFileSync(join(root,'.acb-package'),'AI-Collaboration-Board managed package v1');writeFileSync(join(root,'installation.json'),JSON.stringify({data_directory:join(root,'data')}));
 for(const version of ['v1','v2']){const packageDir=join(root,'versions',version);mkdirSync(join(packageDir,'runtime'),{recursive:true});mkdirSync(join(packageDir,'apps','cli','dist'),{recursive:true});copyFileSync(process.execPath,join(packageDir,'runtime','node.exe'));writeFileSync(join(packageDir,'apps','cli','dist','main.js'),`console.log(JSON.stringify({version:${JSON.stringify(version)},args:process.argv.slice(2),data:process.env.WITCHUP_DATA_DIR,native:process.env.CODEX_THREAD_ID}));`);}
 const injection=join(root,'untrusted-preload.js');writeFileSync(injection,"throw new Error('UNTRUSTED_NODE_OPTIONS_EXECUTED');");
 const args=['--profile','example','progress','owned','--from-file',join(root,'literal 中文验收 $() & input.json')];for(const version of ['v1','v2']){writeFileSync(join(root,'current.json'),JSON.stringify({version}));const result=JSON.parse(execFileSync(shell,['-NoProfile','-NonInteractive','-File',join(root,'CLI.ps1'),...args],{env:{...process.env,CODEX_THREAD_ID:'owned-native-session',NODE_OPTIONS:'--require '+JSON.stringify(injection)},encoding:'utf8',windowsHide:true}));assert.equal(result.version,version);assert.deepEqual(result.args,args);assert.equal(result.native,'owned-native-session');assert.equal(result.data,join(root,'data'));}
});
