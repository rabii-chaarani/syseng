import {For,Show,createSignal} from 'solid-js'
import {ChevronRight} from 'lucide-solid'
import Button from '@suid/material/Button'
import {Correspondences} from './Correspondences'
import {starts} from './Frame'
import type {Navigation} from './navigation'
import {startProject,type Project} from './project'
import {call,displayName,pointsFor,stageTitle,stages,type Trace} from './workspace'

type PanelProps = {project:Project,nav:Navigation,approvals:()=>string[]}

export function StartPanel(props:PanelProps) {
  const {inputs,journey,busy,request}=props.project
  const {open}=props.nav
  const {approvals}=props
  const start=(form:HTMLFormElement)=>request(()=>startProject(props.project,props.nav,form))
  function remember(el:HTMLInputElement|HTMLTextAreaElement){
    if(inputs.has(el.name))el.value=inputs.get(el.name)!
    el.oninput=()=>inputs.set(el.name,el.value)
  }
  return <>
  <h2 id="panel-title">{starts[journey()].name}</h2>
  <form onSubmit={e=>{e.preventDefault();start(e.currentTarget)}}>
    <Show when={journey()===1} fallback={<>
      <label>Problem<textarea name="problem" ref={remember} required placeholder="What should this system do?"/></label>
      <label>Stakeholders and constraints<textarea name="answers" ref={remember} placeholder="Who needs it, and how will you know it works?"/></label>
    </>}>
      <label>Repository revision<input name="revision" required value={inputs.get("revision")??"HEAD"} ref={remember}/></label>
      <label>Scope<input name="scope" ref={remember} required placeholder="Path within the current repository"/></label>
      <label>Intended behaviour<textarea name="intent" ref={remember} placeholder="Describe what the implementation should do"/></label>
    </Show>
    <p>{approvals().length? 'Human review at '+approvals().map(displayName).join(', ')+'.':'Automatic decisions at all points.'}</p>
    <div class="actions"><Button onClick={()=>open('settings')}>Approval points</Button><Button variant="contained" type="submit" disabled={busy()}>{busy()?'Working…':journey()?'Examine code':'Start design'}</Button></div>
  </form>
  </>
}

export function SearchPanel(props:{nav:Navigation}){
  const {select,close}=props.nav
  const [filter,setFilter]=createSignal('')
  return <>
  <h2 id="panel-title">Find step</h2>
  <input type="search" aria-label="Step name" value={filter()} onInput={e=>setFilter(e.currentTarget.value)} placeholder="Search workflow"/>
  <For each={stages.filter(item=>(stageTitle(item)+' '+pointsFor(item).join(' ')).toLowerCase().includes(filter().toLowerCase()))} fallback={<p>No matching steps</p>}>
    {item=><button class="result" onClick={()=>{select(stages.indexOf(item));close()}}>{stageTitle(item)}<ChevronRight size={17}/></button>}
  </For>
  </>
}

export function TracePanel(props:PanelProps & {canTrace:boolean}){
  const {panel,selected}=props.nav
  const {status,busy,request}=props.project
  const {approvals}=props
  const [trace,setTrace]=createSignal<Trace>()
  function lookup(elementId:string){
    const current=status()
    if (!current?.revision)return
    request(async()=>{
      setTrace(await call<Trace>('traceModel',{designId:current.designId,revision:current.revision,elementId}))
    })
  }
  return <>
  <h2 id="panel-title">{panel()==='trace'?'Traceability':stageTitle(stages[selected()])}</h2>
  <Show when={panel()==='step'}><p>{stages[selected()]?.text}</p>
    <For each={pointsFor(stages[selected()])}>{name=>
      <div class="review-row"><span>{displayName(name)}</span><span>{approvals().includes(name)?'Human review':'Automatic'}</span></div>
    }</For></Show>
  <Show when={panel()==='trace'}>
    <Show when={props.canTrace} fallback={<p>Open a project with tracing enabled to look up actions and functions.</p>}>
      <Correspondences project={props.project}/>
    </Show>
    <h3>Design evidence</h3>
  </Show>
  <Show when={status()?.revision} fallback={<p>No model is loaded. Start a design or select a repository to inspect the evidence.</p>}>
    <form onSubmit={e=>{e.preventDefault();lookup(String(new FormData(e.currentTarget).get('element')))}}>
      <label>Model element<input name="element" required value={panel()==='step'?stages[selected()]?.label:''} placeholder="Requirement, action or use case"/></label>
      <Button variant="contained" type="submit" disabled={busy()}>Show trace</Button>
    </form>
  </Show>
  <Show when={trace()}>{t=><div class="trace"><For each={t().elements}>{item=><p>{item}</p>}</For>
    <h3>Model observations</h3><For each={t().observations} fallback={<p>No simulation result yet</p>}>{o=><p>{o}</p>}</For>
    <h3>Source evidence {t().sourceRevision}</h3><For each={t().citations} fallback={<p>No linked implementation</p>}>{c=><p>{c}</p>}</For>
    <For each={t().gaps}>{g=><p>{g}</p>}</For></div>}</Show>
  </>
}
