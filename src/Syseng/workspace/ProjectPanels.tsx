import {For,Show,createSignal} from 'solid-js'
import {currentDecision,pointLabel} from './approval'
import {ChevronRight} from 'lucide-solid'
import Button from '@suid/material/Button'
import {Correspondences} from './Correspondences'
import type {Navigation} from './navigation'
import type {Project} from './project'
import {followCurrent,searchModel} from './model'
import {displayName,pointsFor,stageTitle,stages} from './workspace'

type PanelProps = {project:Project,nav:Navigation,approvals:()=>string[]}

export {StartPanel} from './ExaminationPanel'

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
    <For each={pointsFor(stages[selected()])}>{name=><>
      <div class="review-row"><span>{displayName(name)}</span><span>{pointLabel(props.project.status(),name,approvals())}</span></div>
      <Show when={currentDecision(props.project.status(),name)}>{vote=>
        <p>Revision <code>{vote().revision.revisionKey}</code> · Policy <code>{vote().policyRevision}</code></p>}
      </Show>
    </>}</For></Show>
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
