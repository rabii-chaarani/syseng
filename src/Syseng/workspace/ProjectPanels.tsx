import {For,Show,createSignal} from 'solid-js'
import {ChevronRight} from 'lucide-solid'
import Button from '@suid/material/Button'
import {Correspondences} from './Correspondences'
import type {Navigation} from './navigation'
import {startProject,type Project} from './project'
import {followCurrent,searchModel} from './model'
import {displayName,pointsFor,stageTitle,stages} from './workspace'

type PanelProps = {project:Project,nav:Navigation,approvals:()=>string[]}

export function StartPanel(props:PanelProps) {
  const {inputs,busy,request}=props.project
  const {open}=props.nav
  const {approvals}=props
  const start=(form:HTMLFormElement)=>request(()=>startProject(props.project,props.nav,form))
  function remember(el:HTMLInputElement|HTMLTextAreaElement){
    if(inputs.has(el.name))el.value=inputs.get(el.name)!
    el.oninput=()=>inputs.set(el.name,el.value)
  }
  return <>
  <h2 id="panel-title">Model from code</h2>
  <form onSubmit={e=>{e.preventDefault();start(e.currentTarget)}}>
      <label>Repository revision<input name="revision" required value={inputs.get("revision")??"HEAD"} ref={remember}/></label>
      <label>Scope<input name="scope" ref={remember} required placeholder="Path within the current repository"/></label>
      <label>Intended behaviour<textarea name="intent" ref={remember} placeholder="Describe what the implementation should do"/></label>
    <p>{approvals().length? 'Human review at '+approvals().map(displayName).join(', ')+'.':'Automatic decisions at all points.'}</p>
    <div class="actions"><Button onClick={()=>open('settings')}>Approval points</Button><Button variant="contained" type="submit" disabled={busy()}>{busy()?'Working…':'Examine code'}</Button></div>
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
  const {approvals}=props
  return <>
  <h2 id="panel-title">{panel()==='trace'?'Traceability':stageTitle(stages[selected()])}</h2>
  <Show when={panel()==='step'}><p>{stages[selected()]?.text}</p>
    <For each={pointsFor(stages[selected()])}>{name=>
      <div class="review-row"><span>{displayName(name)}</span><span>{approvals().includes(name)?'Human review':'Automatic'}</span></div>
    }</For></Show>
  <TraceSearch project={props.project} nav={props.nav}/>
  <Show when={panel()==='trace'}>
    <h3>Source correspondences</h3>
    <Show when={props.canTrace} fallback={<p>Open a project with tracing enabled to look up actions and functions.</p>}>
      <Correspondences project={props.project}/>
    </Show>
  </Show>
  </>
}

function TraceSearch(props:{project:Project,nav:Navigation}){
  const {model,element,follow,busy}=props.project
  const [query,setQuery]=createSignal('')
  return <>
  <h3>Current model</h3>
  <Show keyed when={model()} fallback={<p>Open SysML files, a model folder or a JSON export to trace model links.</p>}>{graph=>{
    const results=()=>query().trim()?searchModel(graph,query()):[graph.nodes.get(element())].filter(n=>n!==undefined)
    return <>
      <label>Find model element<input type="search" value={query()} placeholder="Short ID, name or path" onInput={e=>setQuery(e.currentTarget.value)}/></label>
      <div class="catalog-items">
        <For each={results()} fallback={<p>No matching element. Try a short ID or qualified name.</p>}>{node=>
          <button disabled={busy()} onClick={()=>followCurrent(model(),node,id=>{follow(id);props.nav.close()})}>
            <strong>{node.shortName&&node.shortName+' · '}{node.name}</strong>
            <small>{node.view} · {node.path}</small>
          </button>}
        </For>
      </div>
    </>
  }}</Show>
  </>
}
