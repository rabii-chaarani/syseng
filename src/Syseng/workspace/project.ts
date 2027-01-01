import {createSignal} from 'solid-js'
import {call,stageIndex,type Status} from './workspace'
import {importModel,modelFiles} from './importModel'
import {rootFor} from './diagram'
import {indexModel,type Model,type View} from './model'
import type {Navigation} from './navigation'

export function createProject() {
  const [view,setView]=createSignal<View|'Stages'>('Architecture')
  const [model,setModel]=createSignal<Model>()
  const [element,setElement]=createSignal('')
  const [fileName,setFileName]=createSignal('')
  const [title,setTitle]=createSignal('')
  const [status,setStatus]=createSignal<Status>()
  const [notice,setNotice]=createSignal('')
  const [busy,setBusy]=createSignal(false)
  const [error,setError]=createSignal('')
  const inputs=new Map<string,string>()
  const last=new Map<View,string>()
  function choose(next:View|'Stages'){
    setView(next)
    const graph=model()
    if(next==='Stages'||!graph)return
    const entries=[...graph.nodes.values()].filter(n=>n.view===next)
    const preferred=next==='Related'?undefined:rootFor(graph,next==='Behaviour')
    const root=entries.find(n=>graph.links.get(n.id)?.some(l=>l.from===n.id&&l.label==='contains'))
    setElement(last.get(next)||preferred||root?.id||entries[0]?.id||'')
  }
  function follow(id:string){
    const node=model()?.nodes.get(id)
    if(node){last.set(node.view,id);setView(node.view);setElement(id)}
  }
  const [progress,setProgress]=createSignal('')
  function load(input:File[],folder:boolean){
    return request(async()=>{
      const files=modelFiles(input,folder)
      const name=folder?files[0].webkitRelativePath.split('/')[0]:files[0].name
      setProgress(/\.json$/i.test(name)?'Opening model…':'OpenSysML is resolving '+files.length+' source file'+(files.length===1?'':'s')+'…')
      const graph=indexModel(await importModel(files,call))
      last.clear()
      setTitle('')
      setModel(graph)
      setStatus(undefined)
      setFileName(files.length===1?files[0].name:name+' · '+files.length+' files')
      setElement('')
      const views=new Set([...graph.nodes.values()].map(n=>n.view))
      choose(views.has('Architecture')?'Architecture':views.has('Behaviour')?'Behaviour':'Related')
      setNotice('')
    })
  }
  async function request(action:()=>Promise<void>){
    if(busy())return
    setBusy(true)
    setError('')
    try{await action()}catch(reason){setError((reason as Error).message)}
    finally{setProgress('');setBusy(false)}
  }
  function closeModel(){last.clear();setModel(undefined);setElement('');setFileName('')}
  return {progress,closeModel,view,model,element,fileName,load,follow,choose,status,setStatus,title,setTitle,notice,setNotice,busy,error,setError,request,inputs}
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
