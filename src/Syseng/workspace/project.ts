import {createSignal} from 'solid-js'
import {call,readWorkspace,stageIndex,type Status} from './workspace'
import {importModel,modelFiles} from './importModel'
import {modelSelection} from './modelSelection'
import {indexModel} from './model'
import type {Navigation} from './navigation'

export function createProject() {
  const selection=modelSelection()
  const [designId,setDesignId]=createSignal('')
  const [title,setTitle]=createSignal('')
  const [status,setStatus]=createSignal<Status>()
  const [notice,setNotice]=createSignal('')
  const [busy,setBusy]=createSignal(false)
  const [error,setError]=createSignal('')
  const inputs=new Map<string,string>()
  const [progress,setProgress]=createSignal('')
  function load(input:File[],folder:boolean){
    return request(async()=>{
      const files=modelFiles(input,folder)
      const name=folder?files[0].webkitRelativePath.split('/')[0]:files[0].name
      setProgress(/\.json$/i.test(name)?'Opening model…':'OpenSysML is resolving '+files.length+' source file'+(files.length===1?'':'s')+'…')
      const graph=indexModel(await importModel(files,call))
      selection.show(graph,files.length===1?files[0].name:name+' · '+files.length+' files')
      setTitle('')
      setStatus(undefined)
      setNotice('')
    })
  }
  function refresh(nav:Navigation){
    return request(async()=>{
      const previous=selection.element()
      selection.closeModel()
      setStatus(undefined)
      setNotice('')
      setProgress('Resolving the current MCP design…')
      const {status:next,modelApiJson}=await readWorkspace(designId())
      const index=stageIndex(next.stageName)
      if(index>=0)nav.select(index)
      setStatus(next)
      setTitle('MCP design')
      selection.setFileName('MCP design')
      setNotice(next.findings?.[0]||next.outcome)
      if(!modelApiJson)return
      const graph=indexModel(JSON.parse(modelApiJson))
      selection.show(graph,'MCP design',previous)
    })
  }
  async function request(action:()=>Promise<void>){
    if(busy())return
    setBusy(true)
    setError('')
    try{await action()}catch(reason){setError((reason as Error).message)}
    finally{setProgress('');setBusy(false)}
  }
  return {...selection,designId,setDesignId,refresh,progress,load,status,setStatus,title,setTitle,notice,setNotice,busy,error,setError,request,inputs}
}

export type Project=ReturnType<typeof createProject>

export function receive(project:Project,nav:Navigation,next:Status) {
  const reason=next.findings?.[0] || next.gaps?.[0]
  if(!next.designId)throw new Error(reason||'The project could not be opened. Check the input and retry.')
  project.setStatus(next)
  const index=stageIndex(next.stageName)
  if(index>=0)nav.select(index)
  project.setNotice(reason||next.outcome)
}

export async function startProject(project:Project,nav:Navigation,form:HTMLFormElement){
  const data=new FormData(form)
  const value=(key:string)=>String(data.get(key)||'').trim()
  const next=await call<Status>('startExamination',{repository:{snapshotKey:value('revision')},scope:value('scope'),intent:[value('intent')].filter(Boolean)})
  receive(project,nav,next)
  project.closeModel()
  project.inputs.clear()
  project.setTitle(value('scope'))
  project.choose('Stages')
  nav.close()
}
