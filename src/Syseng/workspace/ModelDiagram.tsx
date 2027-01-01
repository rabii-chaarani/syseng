import {For,Show,createMemo,createSignal,createEffect,onCleanup,onMount,untrack} from 'solid-js'
import {ArrowLeft,ArrowRight,Minus,Plus,Maximize} from 'lucide-solid'
import {diagram,diagramEntries,drillTargets,type Point} from './diagram'
import type {Model,Wire} from './model'

type Props={graph:Model,selected:string,follow:(id:string)=>void}
function route(left:Point,right:Point,offset:number,height:number,longIndex:number){
  const x=left.x+85,y=left.y+offset,u=right.x-85,v=right.y+offset
  if(right.x-left.x===254)return `M${x} ${y} C${x+43} ${y} ${u-43} ${v} ${u} ${v}`
  const above=left.y<height/2
  const distance=10+longIndex*10
  const lane=above?distance:height-distance
  const a=x+16+longIndex*10,b=u-16-longIndex*10
  const dy=above?-9:9,dx=b>a?9:-9
  return `M${x} ${y} Q${a} ${y} ${a} ${y+dy} V${lane-dy} q0 ${dy} ${dx} ${dy} H${b-dx} q${dx} 0 ${dx} ${-dy} V${v+dy} Q${b} ${v} ${u} ${v}`
}

function routes(scene:ReturnType<typeof diagram>){
  const points=new Map(scene.nodes.map(n=>[n.id,n]))
  let top=0,bottom=0
  const paths=new Map<Wire,string>()
  for(const link of scene.edges){
    const left=points.get(link.from)!,right=points.get(link.to)!
    const group=scene.edges.filter(e=>e.from===link.from&&e.to===link.to)
    const offset=(group.indexOf(link)-(group.length-1)/2)*Math.min(16,48/group.length)
    const index=right.x-left.x===254?0:left.y<scene.height/2?top++:bottom++
    paths.set(link,route(left,right,offset,scene.height,index%6))
  }
  return paths
}

type Scene=ReturnType<typeof diagram>
type DiagramState=ReturnType<typeof diagramState>

function viewport(scene:()=>Scene){
  const [zoom,setZoom]=createSignal(1)
  let canvas!:HTMLDivElement
  const [width,setWidth]=createSignal(0)
  onMount(()=>{
    const observer=new ResizeObserver(()=>setWidth(canvas.clientWidth))
    observer.observe(canvas)
    onCleanup(()=>observer.disconnect())
  })
  const fitScale=()=>Math.min(1,width()/scene().width,window.innerHeight*.60/scene().height)
  const dimensions=createMemo(()=>scene().width+'x'+scene().height)
  createEffect(()=>{
    dimensions()
    width()
    const fit=untrack(fitScale)
    setZoom(fit>=.72?fit:1)
  })
  createEffect(()=>{
    scene()
    queueMicrotask(()=>canvas.querySelector('.part-node[aria-pressed=true]')?.scrollIntoView({block:'nearest',inline:'nearest'}))
  })
  const scale=()=>Math.min(zoom(),2)
  return {scale,setZoom,fitScale,width,bind:(el:HTMLDivElement)=>{canvas=el},
    reset:()=>{canvas.scrollLeft=0},pan:(direction:number)=>canvas.scrollBy({left:direction*canvas.clientWidth*.75})}
}

function diagramState(props:Props){
  const graph=props.graph
  const scene=createMemo(()=>diagram(graph,props.selected))
  const view=viewport(scene)
  const [edge,setEdge]=createSignal<Wire>()
  function show(id:string){
    setEdge(undefined)
    props.follow(id)
  }
  const targets=createMemo(()=>drillTargets(graph,props.selected))
  createEffect(()=>{props.selected;setEdge(undefined)})
  const activeWire=createMemo(()=>scene().edges.find(e=>e===edge()))
  const display=(id:string)=>graph.nodes.get(id)?.name||id
  return {graph,scene,view,show,targets,activeWire,setEdge,display,props}
}

function DiagramBar(state:DiagramState){
  const {graph,scene,view,show}=state
  const {scale,setZoom,fitScale}=view
  const title=()=>graph.nodes.get(scene().scope)?.name
  const scopes=createMemo(()=>[...graph.wires.keys()].filter(id=>{
    const node=graph.nodes.get(id)
    return node?.view===(scene().behaviour?'Behaviour':'Architecture')&&graph.wires.get(id)?.length
  }).sort((a,b)=>graph.nodes.get(a)!.path.localeCompare(graph.nodes.get(b)!.path)))
  return <div class="diagram-bar">
    <label>{scene().title}
      <select aria-label="Diagram scope" value={scene().scope} onChange={event=>{show(event.currentTarget.value);view.reset()}}>
        <Show when={!scopes().includes(scene().scope)}><option value={scene().scope}>{title()}</option></Show>
        <For each={scopes()}>{id=><option value={id} selected={id===scene().scope}>{graph.nodes.get(id)?.kind.includes('State')?'State machine · ':''}{graph.nodes.get(id)?.path}</option>}</For>
      </select>
    </label>
    <div class="diagram-tools">
      <button aria-label="Zoom out" disabled={scale()<=.4} onClick={()=>setZoom(Math.max(.4,scale()-.2))}><Minus size={15}/></button>
      <button aria-label="Fit diagram" onClick={()=>setZoom(fitScale())}><Maximize size={15}/></button>
      <button aria-label="Zoom in" disabled={scale()>=2} onClick={()=>setZoom(Math.max(.4,scale()+.2))}><Plus size={15}/></button>
    </div>
  </div>
}

function DiagramPicker(state:DiagramState){
  const {scene,graph,show,setEdge,activeWire,props}=state
  const entries=createMemo(()=>diagramEntries(graph,scene()))
  return <div class="diagram-bar">
    <label>Jump to node or link
      <select onChange={event=>{
        const field=event.currentTarget
        const entry=entries()[field.selectedIndex-1]
        if(!entry)return
        if('node' in entry)show(entry.node.id)
        else setEdge(entry.wire)
      }}>
        <option value="">Select from this diagram</option>
        <For each={entries()}>{entry=>
          <option selected={'wire' in entry?activeWire()===entry.wire:!activeWire()&&props.selected===entry.node.id}>{entry.label}</option>}
        </For>
      </select>
    </label>
  </div>
}

function Wires(state:DiagramState){
  const {scene,activeWire,setEdge,display,props}=state
  const paths=createMemo(()=>routes(scene()))
  return <svg viewBox={'0 0 '+scene().width+' '+scene().height} width="100%" height="100%" aria-label="Connections">
    <defs><marker id="direction" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse"><path d="M0 0L10 5L0 10Z" fill="#f9f9ff"/></marker></defs>
    <For each={scene().edges}>{link=>{
      const path=paths().get(link)!
      const caption=()=>display(link.from)+' → '+display(link.to)+' '+link.label
      return <g role="button" tabindex="0" aria-label={caption()} onClick={()=>setEdge(link)}
        onKeyDown={e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();setEdge(link)}}}
        class="wire" classList={{lit:activeWire()===link||link.from===props.selected||link.to===props.selected}}>
        <title>{caption()}</title>
        <path d={path} stroke="transparent" stroke-width="12" fill="none"/>
        <path class="line" d={path} fill="none" marker-end={scene().behaviour?'url(#direction)':undefined}/>
      </g>
    }}</For>
  </svg>
}

function Nodes(state:DiagramState){
  const {scene,graph,show,props,view:{scale}}=state
  return <For each={scene().nodes}>{point=>{
    const node=graph.nodes.get(point.id)!
    const terminal=node.path==='Actions::Action::start'||node.path==='Actions::Action::done'
    return <button class="part-node" classList={{action:scene().behaviour,terminal}} aria-pressed={props.selected===point.id}
      title={node.path} style={{left:point.x*scale()+'px',top:point.y*scale()+'px',transform:'translate(-50%,-50%) scale('+scale()+')'}}
      onClick={()=>show(point.id)}>
      <small>{node.kind.replace(/Definition|Usage/g,'').replace(/([a-z])([A-Z])/g,'$1 $2')}</small>
      <strong>{node.name}</strong>
    </button>
  }}</For>
}

export default function Diagram(props:Props){
  const state=diagramState(props)
  const {graph,scene,show,targets,activeWire,display,view}=state
  const {scale,width}=view
  return <section class="model-diagram" aria-label={scene().title}>
    <DiagramBar {...state}/>
    <DiagramPicker {...state}/>
    <For each={targets()}>{node=>
      <button class="drill" title={node.path} onClick={()=>{show(node.id);view.reset()}}>Open {node.context?node.path:node.name} <ArrowRight size={16}/></button>}
    </For>
    <Show when={activeWire()}>{link=><div class="edge-detail">
      {display(link().from)} → {display(link().to)} · {link().label||(scene().title==='State machine'?'Transition':'Sequence')}
      <Show when={graph.nodes.has(link().id)}><button onClick={()=>show(link().id)}>Inspect link <ArrowRight size={15}/></button></Show>
    </div>}</Show>
    <div ref={view.bind} class="diagram-canvas" tabindex="0" aria-label="Scrollable model diagram">
      <div class="drawing" style={{width:scene().width*scale()+'px',height:scene().height*scale()+'px'}}>
        <Wires {...state}/>
        <Nodes {...state}/>
      </div>
    </div>
    <Show when={scene().width*scale()>width()+1}>
      <div class="pan-tools">
        <button aria-label="Pan left" onClick={()=>view.pan(-1)}><ArrowLeft size={16}/></button>
        <span>{scene().nodes.length} nodes · {scene().edges.length} links</span>
        <button aria-label="Pan right" onClick={()=>view.pan(1)}><ArrowRight size={16}/></button>
      </div>
    </Show>
  </section>
}
