import {createSignal} from 'solid-js'
import type {Examination} from './examination'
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
  const [repository,setRepository]=createSignal({pin:'',scope:''})
  const [examination,setExamination]=createSignal<Examination>()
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
    return request(()=>reloadDesign(nav))
  }
  async function reloadDesign(nav:Navigation){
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
  }
  async function request(action:()=>Promise<void>){
    if(busy())return
    setBusy(true)
    setError('')
    try{await action()}catch(reason){setError((reason as Error).message)}
    finally{setProgress('');setBusy(false)}
  }
  return {...selection,repository,setRepository,examination,setExamination,designId,setDesignId,refresh,reloadDesign,progress,load,status,setStatus,title,setTitle,notice,setNotice,busy,error,setError,request,inputs}
}

export type Project=ReturnType<typeof createProject>
