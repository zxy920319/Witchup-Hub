import {createHash} from 'node:crypto';

function compareCodepoints(left:string,right:string){
  const a=[...left],b=[...right];
  for(let i=0;i<Math.min(a.length,b.length);i++){const delta=a[i]!.codePointAt(0)!-b[i]!.codePointAt(0)!;if(delta)return delta;}
  return a.length-b.length;
}
/** Canonical context JSON: Unicode codepoint keys, safe integers, unchanged arrays. */
export function canonicalJSON(value:unknown):string{
  const visiting=new Set<object>();
  function encode(value:unknown):string{
    if(value===null)return 'null';
    if(typeof value==='string'){
      for(const point of value){const code=point.codePointAt(0)!;if(code>=0xd800&&code<=0xdfff)throw new Error('INVALID_UNICODE');}
      return JSON.stringify(value);
    }
    if(typeof value==='boolean')return String(value);
    if(typeof value==='number'){if(!Number.isSafeInteger(value))throw new Error('UNSAFE_CONTEXT_NUMBER');return String(value===0?0:value);}
    if(typeof value!=='object'||visiting.has(value))throw new Error('INVALID_CONTEXT_VALUE');
    visiting.add(value);
    try{
      if(Array.isArray(value))return '['+Array.from(value,encode).join(',')+']';
      const prototype=Object.getPrototypeOf(value);if(prototype!==Object.prototype&&prototype!==null)throw new Error('INVALID_CONTEXT_VALUE');
      const record=value as Record<string,unknown>;
      return '{'+Object.keys(record).sort(compareCodepoints).map(key=>encode(key)+':'+encode(record[key])).join(',')+'}';
    }finally{visiting.delete(value);}
  }
  return encode(value);
}
export const contentHash=(value:unknown)=>createHash('sha256').update(canonicalJSON(value),'utf8').digest('hex');
