import {For,Show,createSignal} from 'solid-js'
import Button from '@suid/material/Button'
import {call} from './workspace'
import {checkExamination,examinationBrief,type Examination} from './examination'
import type {Project} from './project'
import type {Navigation} from './navigation'

export function StartPanel(props:{project:Project,nav:Navigation,approvals:()=>string[]}){
  const {inputs,repository,busy,request,examination,setExamination}=props.project
  const [copied,setCopied]=createSignal(false)
  const select=()=>request(async()=>{
    const snapshotKey=repository().pin
    const scope=(inputs.get('scope')??repository().scope).trim()
    const intent=[(inputs.get('intent')||'').trim()].filter(Boolean)
    const status=await call<Examination>('startExamination',{repository:{snapshotKey},scope,intent})
    checkExamination(status,snapshotKey,scope)
    setExamination(status)
    setCopied(false)
  })
  const refresh=(current:Examination)=>request(async()=>{
    const {id,scope}=current.examinationIntake
    setExamination(undefined)
    const status=await call<Examination>('readExamination',{intakeId:id})
    checkExamination(status,repository().pin,scope,id)
    setExamination(status)
    setCopied(false)
  })
  const copy=(current:Examination)=>request(async()=>{
    await navigator.clipboard.writeText(examinationBrief(current))
    setCopied(true)
  })
  return <>
    <h2 id="panel-title">Model from code</h2>
    <Show when={repository().pin} fallback={<p>Open an enrolled project to select its source revision. In your agent host, use <code>syseng_examine_codebase</code> to examine code without changing it.</p>}>
      <p>Enrolled revision · <code>{repository().pin}</code></p>
      <Show when={examination()} fallback={
        <form onSubmit={e=>{e.preventDefault();select()}}>
          <label>Scope<input required value={inputs.get('scope')??repository().scope} onInput={e=>inputs.set('scope',e.currentTarget.value)}/></label>
          <label>Intended behaviour<textarea value={inputs.get('intent')||''} onInput={e=>inputs.set('intent',e.currentTarget.value)} placeholder="What should this code do?"/></label>
          <p>Save the selection here, then give the request to the agent in this project.</p>
          <div class="actions"><Button onClick={()=>props.nav.open('settings')}>Approval points</Button><Button variant="contained" type="submit" disabled={busy()}>Prepare request</Button></div>
        </form>}>
        {current=><>
          <h3>{current().examinationIntake.scope}</h3>
          <p role="status">{current().examinationIntake.examinationId?'Evidence received':current().outcome==='blocked'?'Clarification needed':'Waiting for the agent'}</p>
          <For each={current().citations}>{citation=><p>{citation}</p>}</For>
          <For each={current().gaps}>{gap=><p>Gap · {gap}</p>}</For>
          <label>Request for your agent host<textarea readOnly rows={5} value={examinationBrief(current())}/></label>
          <div class="actions">
            <Button disabled={busy()} onClick={()=>setExamination(undefined)}>Change scope</Button>
            <Button disabled={busy()} onClick={()=>refresh(current())}>Refresh</Button>
            <Button disabled={busy()} variant="contained" onClick={()=>copy(current())}>{copied()?'Copied':'Copy request'}</Button>
          </div>
        </>}
      </Show>
    </Show>
  </>
}
