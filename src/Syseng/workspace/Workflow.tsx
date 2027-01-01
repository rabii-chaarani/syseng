import { createSignal, For, Show } from 'solid-js'
import { ArrowUpRight, CircleAlert, Maximize, Minus, Plus, X, Box } from 'lucide-solid'
import { decisionLabel } from './approval'
import { behaviour, pointName, stageIndex, stageTitle, stages, type Status } from './workspace'

// Two rows follow one continuous path, returning from right to left.
const position = (index:number) => 7 + (index < 7 ? index : stages.length-1-index)*13.7

type WorkflowProps = {
  list: boolean, selected: number, select: (index: number) => void,
  approvals: string[], status?: Status, inspect: () => void
}

export default function Workflow(props:WorkflowProps){
  const label = (i:number) => {
    const stage=stages[i]
    const point=pointName(stage)
    const decision=props.status?.currentDecisions?.find(d=>d.revision.stageName===point)
    if (decision && decision.outcome !== 'accepted' && decision.outcome !== 'complete') return decision.outcome
    return decisionLabel(point,props.approvals,decision?.origin)
  }
  const blocked = () => props.status?.outcome === 'blocked' || props.status?.outcome === 'failed'
  const [zoom, setZoom] = createSignal(1)
  return <Show when={!props.list} fallback={<StageList {...props} label={label}/>}>
    <StageMap {...props} label={label} zoom={zoom()}/>
    <div class="zoom" aria-label="Map controls">
      <button aria-label="Zoom in" disabled={zoom()>=1.8} onClick={()=>setZoom(v=>v+.2)}><Plus size={21}/></button>
      <output>{Math.round(zoom()*100)}%</output>
      <button aria-label="Zoom out" disabled={zoom()<=.81} onClick={()=>setZoom(v=>v-.2)}><Minus size={21}/></button>
      <button aria-label="Fit map" onClick={()=>setZoom(1)}><Maximize size={19}/></button>
    </div>
    <Show when={blocked()}><div class="blocker"><CircleAlert size={18}/> {props.status?.findings?.[0]||'Check the current model findings.'}</div></Show>
  </Show>
}

type Labelled = WorkflowProps & {label:(index:number)=>string}
function StageList(props:Labelled){
  const row=(stage:typeof stages[number])=>{
    const index=stages.indexOf(stage)
    return <li>
      <button aria-pressed={props.selected===index} onClick={()=>props.select(index)}>
        <small>{stage.id}</small><span>{stage.label}</span><span>{props.label(index)}</span>
      </button>
      <Show when={props.selected===index}>
        <div class="row-detail">{stage.text}
          <button class="link" onClick={props.inspect}>{props.status?.revision ? 'Show in model' : 'Step details'} <ArrowUpRight size={16}/></button>
        </div>
      </Show>
    </li>
  }
  return <ol class="stage-list">
      <For each={stages}>{stage=>stage===behaviour[0] ?
        <li class="behaviour-group">
          <h3 id="behaviour-list-title">5 · Behaviour</h3>
          <ol aria-labelledby="behaviour-list-title"><For each={behaviour}>{row}</For></ol>
        </li> : !stage.parent && row(stage)}
      </For>
    </ol>
}

function StageMap(props:Labelled & {zoom:number}){
  return <div class="map-scroll">
      <div class="diagram" style={{width: (props.zoom*100)+'%'}}>
        <svg class="routes" viewBox="0 0 1000 480" preserveAspectRatio="none" aria-hidden="true">
          <path class="flow" d="M70 90 H892 Q960 90 960 159 V321 Q960 390 892 390 H70"/>
          <For each={[0,1,2,3,4,5]}>{column=>
            <path class="directions" d={'M'+(135+column*137)+' 84l6 6-6 6 M'+(141+column*137)+' 384l-6 6 6 6'}/>
          }</For>
          <path class="directions" d="M954 234l6 6 6-6"/>
        </svg>
        <div class="behaviour-band" aria-hidden="true">
          <span>5 · Behaviour</span>
        </div>
        <For each={stages}>{(stage,i)=>{
          const edge=i()===0||i()===stages.length-1
          return <button class="node" classList={{edge,lower:i()>=7,active:props.selected===i(),actual:i()===stageIndex(props.status?.stageName||'')}}
            style={{left:position(i())+'%',top:i()<7?'90px':'390px'}}
            aria-label={stageTitle(stage)+' · '+props.label(i())} aria-pressed={props.selected===i()}
            onClick={()=>props.select(i())}>
            <span class="dot"/><span class="caption"><small>{stage.id}</small>{stage.short||stage.label}</span>
          </button>
        }}</For>
        <StepDetail {...props}/>
      </div>
    </div>
}

function StepDetail(props:Labelled){
  const current=()=>stages[props.selected]
  return <Show when={current()}>{stage=>
          <section aria-live="polite" class="detail" classList={{lower:props.selected>=7}} style={{'--anchor':position(props.selected)+'%', '--pos':position(props.selected)+'cqw'}}>
            <div class="detail-title"><Box size={21}/><div><Show when={stage().parent}><small class="parent-name">{stage().parent}</small></Show><h2>{stage().id} · {stage().label}</h2></div>
              <button class="icon" aria-label="Dismiss step" onClick={()=>props.select(-1)}><X size={18}/></button>
            </div>
            <p>{stage().text}</p>
            <div class="meta"><span>Decision</span><strong>{props.label(props.selected)}</strong></div>
            <button class="light" onClick={props.inspect}>{props.status?.revision ? 'Show in model' : 'Step details'} <ArrowUpRight size={18}/></button>
          </section>
        }</Show>
}
