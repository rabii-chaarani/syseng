import {For,Show,createSignal,onCleanup} from 'solid-js'
import Button from '@suid/material/Button'
import {call} from './workspace'
import type {Project} from './project'

type Reply = {
  counterparts:string[], clarificationFor?:string, traceGapFor?:string, outsideScopeFor?:string
}

function correspondenceLookup(project:Project){
  const {request,setError}=project
  const [reply,setReply]=createSignal<Reply>()
  const [direction,setDirection]=createSignal('actionEndpoint')
  const action=()=>direction()==='actionEndpoint'
  let generation=0
  onCleanup(()=>generation++)
  function clear(){
    generation++
    setReply(undefined)
    setError('')
  }
  function lookup(form:HTMLFormElement){
    clear()
    const current=generation
    request(async()=>{
      const result=await lookupTrace(form,direction())
      if(current===generation)setReply(result)
    })
  }
  return {reply,direction,setDirection,action,lookup,clear}
}

export function Correspondences(props:{project:Project}){
  const {busy}=props.project
  const {reply,direction,setDirection,action,lookup,clear}=correspondenceLookup(props.project)
  return <form onSubmit={e=>{e.preventDefault();lookup(e.currentTarget)}} onInput={clear}>
    <fieldset disabled={busy()}>
      <legend>Model and code · UC09</legend>
      <label>Model snapshot<input name="model" required/></label>
      <label>Model entry<input name="entry" required placeholder="model/system_model.sysml"/></label>
      <label>Repository snapshot<input name="repository" required/></label>
      <label>Direction<select value={direction()} onChange={e=>{clear();setDirection(e.currentTarget.value)}}>
        <option value="actionEndpoint">Action → functions</option>
        <option value="functionEndpoint">Function → actions</option>
      </select></label>
      <label>{action()?'Model action':'Source function'}<input name="selection" required placeholder={action()?'Timer::Tick':'timer.go::Tick'}/></label>
      <div class="actions"><Button type="submit" variant="contained">{busy()?'Looking up…':action()?'Find functions':'Find actions'}</Button></div>
    </fieldset>
    <div role="status" class="trace"><Show when={reply()}>{r=><Matches result={r()}/>}</Show></div>
  </form>
}

function lookupTrace(form:HTMLFormElement,endpointKind:string){
  const data=new FormData(form)
  const field=(name:string)=>String(data.get(name)||'').trim()
  return call<Reply>('trace',{
    model:{snapshotKey:field('model'),modelEntry:field('entry')},
    repository:{snapshotKey:field('repository')},
    endpointKind,selection:field('selection')
  })
}

function Matches(props:{result:Reply}){
  const result=props.result
  return <For each={result.counterparts} fallback={<p>{result.clarificationFor?'Several entries match. Enter a qualified name.':
    result.outsideScopeFor?'This selection is outside the project scope.':
    result.traceGapFor?'No link was recorded for this selection.':'No trace result was returned.'}</p>}>
    {name=><p>{name}</p>}
  </For>
}
