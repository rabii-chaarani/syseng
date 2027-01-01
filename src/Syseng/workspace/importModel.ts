import type {call} from './workspace'

export function modelFiles(files:File[],folder:boolean){
  const sources=files.filter(f=>/\.sysml$/i.test(f.name))
  if(folder&&sources.length===0)throw new Error('This folder contains no .sysml files.')
  if(!folder&&files.length===1&&/\.json$/i.test(files[0].name))return files
  if(!sources.length||(!folder&&sources.length!==files.length)){
    throw new Error('Choose one JSON export or one or more .sysml files.')
  }
  return sources
}

export async function importModel(files:File[],send:typeof call){
  if(files.length===1&&/\.json$/i.test(files[0].name)){
    const text=await files[0].text()
    try{return JSON.parse(text)}catch{throw new Error('Choose a valid SysML API JSON export.')}
  }
  const sources=await Promise.all(files.map(async file=>({
    path:file.webkitRelativePath||file.name,contents:await file.text()
  })))
  return send<unknown>('importModel',{files:sources})
}
