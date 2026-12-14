import sharp from 'sharp';
import {createHash} from 'node:crypto';
import {CommandError} from './commands.ts';
const maximumBytes=10*1024*1024,maximumPixels=20000000,maximumFrames=100;
let decoding=0;
const fail=(status:number,code:string):never=>{throw new CommandError(status,code);};
function signature(bytes:Buffer){if(bytes.length>=8&&bytes.subarray(0,8).equals(Buffer.from([137,80,78,71,13,10,26,10])))return 'png';if(bytes.length>=3&&bytes[0]===255&&bytes[1]===216&&bytes[2]===255)return 'jpeg';if(bytes.length>=12&&bytes.toString('ascii',0,4)==='RIFF'&&bytes.toString('ascii',8,12)==='WEBP')return 'webp';return null;}
// The pinned decoder treats APNG as a single frame; never serve unchecked frames.
function staticPng(bytes:Buffer){let offset=8;while(offset<bytes.length){if(bytes.length-offset<12)return fail(422,'INVALID_IMAGE');const length=bytes.readUInt32BE(offset);if(length>bytes.length-offset-12)return fail(422,'INVALID_IMAGE');const type=bytes.toString('ascii',offset+4,offset+8);if(['acTL','fcTL','fdAT'].includes(type))return fail(422,'IMAGE_ANIMATION_UNSUPPORTED');offset+=length+12;if(type==='IEND')return;}return fail(422,'INVALID_IMAGE');}
/** Local owned bytes only. Header metadata alone never establishes a valid image. */
export async function validateImage(input:Buffer,mediaType:string){
 if(!Buffer.isBuffer(input)||!input.length)return fail(422,'INVALID_IMAGE');if(input.length>maximumBytes)return fail(413,'PAYLOAD_TOO_LARGE');
 const format=signature(input);if(!format)return fail(422,'INVALID_IMAGE');if(mediaType!=='image/'+format)return fail(422,'IMAGE_TYPE_MISMATCH');if(format==='png')staticPng(input);if(decoding>=2)return fail(429,'IMAGE_DECODE_BUSY');decoding++;
 try{
  const bytes=Buffer.from(input),decoder=sharp(bytes,{animated:true,failOn:'warning',limitInputPixels:maximumPixels,limitInputChannels:4}).timeout({seconds:10}),metadata=await decoder.metadata(),width=metadata.width??0,height=metadata.pageHeight??metadata.height??0,frames=metadata.pages??1;
  if(metadata.format!==format||!Number.isSafeInteger(width)||!Number.isSafeInteger(height)||width<1||height<1||frames<1)return fail(422,'INVALID_IMAGE');if(frames>maximumFrames||width*height*frames>maximumPixels)return fail(413,'PAYLOAD_TOO_LARGE');
  const decoded=await decoder.raw().toBuffer({resolveWithObject:true});if(decoded.info.width!==width||decoded.info.height!==height*frames||decoded.data.length!==decoded.info.width*decoded.info.height*decoded.info.channels)return fail(422,'INVALID_IMAGE');decoded.data.fill(0);
  return {bytes,width,height,frames,media_type:mediaType,byte_length:bytes.length,sha256:createHash('sha256').update(bytes).digest('hex')};
 }catch(error){if(error instanceof CommandError)throw error;if(error instanceof Error&&/pixel limit/i.test(error.message))return fail(413,'PAYLOAD_TOO_LARGE');return fail(422,'INVALID_IMAGE');}finally{decoding--;}
}
