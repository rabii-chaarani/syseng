import {For,Show,createEffect,createMemo,createSignal} from 'solid-js'
import {Box,Waypoints,Layers,ArrowRight,ArrowLeft} from 'lucide-solid'
import type {Project} from './project'
import {followCurrent,searchModel,tracePaths,type Link,type Model,type ModelNode} from './model'
import './viewer.css'
import Diagram from './ModelDiagram'

function kindLabel(kind:string){
  return kind.replace(/(Definition|Usage)$/,'').replace(/([a-z])([A-Z])/g,'$1 $2')
}

export default function ModelViewer(props:{project:Project}){
  return <Show keyed when={props.project.model()} fallback={<EmptyModel/>}>{graph=>
    <Viewer project={props.project} graph={graph}/>}
  </Show>
}

function Viewer(props:{project:Project,graph:Model}){
  const {element,view,model}=props.project
  const {graph}=props
  let viewer!:HTMLDivElement
  function inspect(){
    const details=viewer.querySelector<HTMLDetailsElement>('.inspect')
    if(details)details.open=true
    viewer.querySelector<HTMLElement>('.focus-node')?.focus()
  }
  const follow=(id:string)=>followCurrent(model(),graph.nodes.get(id),props.project.follow)
  return <div ref={viewer} class="viewer" classList={{visual:view()!=='Related'}}>
      <Catalog graph={graph} project={props.project} follow={follow} inspect={inspect}/>
      <Show when={view()!=='Related'&&element()}>
        <Diagram graph={graph} selected={element()} follow={follow}/>
      </Show>
      <Show keyed when={graph.nodes.get(element())} fallback={<p>No elements in this view.</p>}>{node=>
        <Show when={view()!=='Related'} fallback={<Neighbourhood graph={graph} node={node} follow={follow}/>}>
          <details class="inspect" open>
            <summary>Model links and SysML source · {node.name}</summary>
            <Neighbourhood graph={graph} node={node} follow={follow}/>
          </details>
        </Show>}
      </Show>
    </div>
}

function Catalog(props:{graph:Model,project:Project,follow:(id:string)=>void,inspect:()=>void}){
  const {graph,follow}=props
  const {view,element,previous,back,model}=props.project
  const [query,setQuery]=createSignal('')
  createEffect(()=>{view();setQuery('')})
  const results=createMemo(()=>query().trim()?searchModel(graph,query()):
    [...graph.nodes.values()].filter(n=>n.view===view()))
  return <section class="catalog">
    <Show when={previous()}>{node=>
      <button class="trace-back" title={node().path} onClick={()=>{if(model()===graph)back()}}>
        <ArrowLeft size={16}/> Back to {node().name}
      </button>}
    </Show>
    <Show when={element()}><button class="trace-jump" onClick={props.inspect}>Model links <ArrowRight size={16}/></button></Show>
    <label for="element-search">Find model element</label>
    <input id="element-search" type="search" value={query()} placeholder="Search all views" onInput={e=>setQuery(e.currentTarget.value)}/>
    <Show when={view()==='Related'||query().trim()}><div class="catalog-items">
      <For each={results()} fallback={<p>No matching elements.</p>}>{n=>
        <button title={n.path} aria-pressed={element()===n.id} onClick={()=>{follow(n.id);setQuery('')}}>
          <span>{n.shortName&&n.shortName+' · '}{n.name}</span><small>{kindLabel(n.kind)}{n.context?' · '+n.context:''}</small>
        </button>}
      </For>
    </div></Show>
  </section>
}

function EmptyModel(){
  return <section class="empty-model">
    <div class="view-symbols" aria-hidden="true"><Box/><span/><Waypoints/><span/><Layers/></div>
    <h2>Explore an existing model</h2>
    <p>Choose <strong>Open files</strong> for SysML sources or a JSON export. Use <strong>Open folder</strong> for a model with imports. OpenSysML resolves the selected sources locally.</p>
    <p>For Syseng, select the <code>model</code> folder so imports in <code>system_model.sysml</code> resolve.</p>
    <p>For a new design, describe your problem in your agent host. The agent calls <code>syseng_design</code> through MCP.</p>
  </section>
}

type Selection={graph:Model,node:ModelNode,follow:(id:string)=>void}

function Neighbourhood(props:Selection){
  const links=props.graph.links.get(props.node.id)??[]
  return <section class="neighbourhood" aria-label="Model relationships">
    <div class="focus-node" tabindex="-1" aria-live="polite">
      <small>{kindLabel(props.node.kind)}</small>
      <h2>{props.node.shortName&&props.node.shortName+' · '}{props.node.name}</h2><p>{props.node.path}</p>
    </div>
    <TraceRoutes {...props}/>
    <div class="branches">
      <Branch {...props} incoming links={links.filter(l=>l.to===props.node.id)}/>
      <Branch {...props} links={links.filter(l=>l.from===props.node.id)}/>
    </div>
    <Show when={props.node.source}><details><summary>SysML source</summary><pre>{props.node.source}</pre></details></Show>
  </section>
}

function Branch(props:Selection & {links:Link[],incoming?:boolean}){
  return <section class="branch">
    <h3>{props.incoming?'Incoming':'Outgoing'} · {props.links.length}</h3>
    <For each={props.links} fallback={<p>No links recorded</p>}>{link=>{
      const id=props.incoming?link.from:link.to
      const target=props.graph.nodes.get(id)
      return <button disabled={!target} title={target?.path||id} onClick={()=>props.follow(id)}>
        <small>{props.incoming?<ArrowLeft size={15}/>:<ArrowRight size={15}/>}{link.label}</small>
        <strong>{target?.shortName&&target.shortName+' · '}{target?.name||'Unresolved link'}</strong>
        <span>{target?target.view+' · '+kindLabel(target.kind)+(target.context?' · '+target.context:''):id}</span>
      </button>
    }}</For>
  </section>
}


function TraceRoutes(props:Selection){
  const paths=tracePaths(props.graph,props.node.id).filter(path=>path.length>2)
  const [filter,setFilter]=createSignal('')
  const matches=createMemo(()=>paths.filter(path=>path.slice(1).some(n=>
    [n.view,n.path,n.name,n.shortName,n.kind].some(value=>value?.toLowerCase().includes(filter().trim().toLowerCase())))))
  return <Show when={paths.length}>
    <details class="routes" open={paths.length<=12}>
      <summary>Indirect model paths · {paths.length}</summary>
      <p>Each path follows recorded links. Verification cases describe checks. Execution results are separate.</p>
      <Show when={paths.length>12}>
        <input type="search" aria-label="Filter paths" placeholder="Filter by element or view" onInput={e=>setFilter(e.currentTarget.value)}/>
      </Show>
      <div class="catalog-items">
        <For each={matches()} fallback={<p>No matching paths.</p>}>{path=>{
          const end=path.at(-1)!
          return <button title={end.path} onClick={()=>props.follow(end.id)}>
            <small>{end.view} · {kindLabel(end.kind)}</small>
            <strong>{end.shortName&&end.shortName+' · '}{end.name}</strong>
            <small>Via {path.slice(1,-1).map(n=>n.shortName||(n.context?n.path:n.name)).join(' / ')}</small>
            <Show when={end.context}><small>{end.path}</small></Show>
          </button>
        }}</For>
      </div>
    </details>
  </Show>
}
