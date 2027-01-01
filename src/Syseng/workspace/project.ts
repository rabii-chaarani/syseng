import {createSignal} from 'solid-js'
import {call,stageIndex,type Status} from './workspace'
import type {Navigation} from './navigation'

export function createProject(nav:Navigation) {
  const [journey,setJourney]=createSignal(0)
  const [title,setTitle]=createSignal('')
  const [status,setStatus]=createSignal<Status>()
  const [notice,setNotice]=createSignal('')
  const [busy,setBusy]=createSignal(false)
  const [error,setError]=createSignal('')
  const inputs=new Map<string,string>()
  function choose(index:number) {
    if(journey()!==index){
      setJourney(index)
      setTitle('')
      setStatus(undefined)
      nav.select(0)
      setNotice('')
    }
    nav.open('start')
  }
  async function request(action:()=>Promise<void>){
    if(busy())return
    setBusy(true)
    setError('')
    try{await action()}catch(reason){setError((reason as Error).message)}
    finally{setBusy(false)}
  }
  return {journey,choose,status,setStatus,title,setTitle,notice,setNotice,busy,error,setError,request,inputs}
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
  const code=project.journey()===1
  const next=code
    ? await call<Status>('startExamination',{repository:{snapshotKey:value('revision')},scope:value('scope'),intent:[value('intent')].filter(Boolean)})
    : await call<Status>('startDesign',{problem:value('problem'),answers:[value('answers')].filter(Boolean)})
  receive(project,nav,next)
  project.inputs.clear()
  project.setTitle(value(code?'scope':'problem'))
  nav.close()
}
