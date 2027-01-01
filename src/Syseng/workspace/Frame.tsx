import {For,Show} from 'solid-js'
import {ArrowLeft,ArrowRight,Box,ChevronsRight,ChevronLeft,ChevronRight,CodeXml,GitBranch,List,Network,Plus,RefreshCw,Search,SlidersHorizontal} from 'lucide-solid'
import type {Navigation} from './navigation'
import {receive,type Project} from './project'
import type {Reviews} from './settings'
import {call,type Status} from './workspace'

export const starts = [
    {name:'Design a system',code:'UC01',icon:Box},
    {name:'Model from code',code:'UC14',icon:CodeXml}
  ]

export function Sidebar(props:{nav:Navigation,project:Project,reviews:Reviews}){
  const {setCollapsed,open}=props.nav
  const {choose,journey}=props.project
  const {mode,approvals}=props.reviews
  return <aside>
    <div class="brand"><ChevronsRight size={32} strokeWidth={3}/><span>syseng</span>
      <button class="icon collapse" aria-label="Collapse sidebar" onClick={()=>setCollapsed(true)}><ChevronLeft size={18}/></button>
    </div>
    <h2>Workflows</h2>
    <nav aria-label="Workflows">
      <h3>Modelling</h3>
      <For each={starts}>{(item,i)=>
        <button aria-pressed={journey()===i()} onClick={()=>choose(i())}><item.icon/>{item.name}<small>{item.code}</small></button>
      }</For>
      <h3>Review</h3>
      <button onClick={()=>open('trace')}><GitBranch/>Traceability<small>UC09</small></button>
      <button onClick={()=>open('settings')}><SlidersHorizontal/>Approval points</button>
    </nav>
    <button class="policy" onClick={()=>open('settings')}><span>{mode()}</span>
    <small>{approvals().length===1?'1 review point':approvals().length? approvals().length+' review points':'No approvals'}</small><ChevronRight size={17}/></button>
  </aside>
}

export function Header(props:{nav:Navigation,project:Project}){
  const {setCollapsed,open}=props.nav
  const {title,journey,status,busy,request}=props.project
  const refresh=()=>request(async()=>{
    const next=await call<Status>('readWorkspace',{designId:status()?.designId})
    receive(props.project,props.nav,next)
  })
  return <header>
    <div class="bread"><button class="icon expand" aria-label="Expand sidebar" onClick={()=>setCollapsed(false)}><ChevronRight size={18}/></button>
      Syseng<span>/</span>Workflows
    </div>
    <button class="find" onClick={()=>open('search')}><Search size={19}/> Find step <kbd>{navigator.platform.includes('Mac')?'⌘':'Ctrl'} K</kbd></button>
    <div class="heading">
      <h1>{title()||starts[journey()].name}</h1>
      <p>{starts[journey()].code} <span>·</span> {status()?.stageName||'New project'}</p>
    </div>
    <Show when={status()} fallback={<button class="start" onClick={()=>open('start')}><Plus size={18}/>{journey()?'Select codebase':'Start design'}</button>}>
      <button class="start" disabled={busy()} onClick={refresh}><RefreshCw size={16}/>Refresh</button>
    </Show>
  </header>
}

export function Footer(props:{nav:Navigation}){
  const {move,list,setList}=props.nav
  return <footer>
    <div class="legend"><span>Workflow order</span></div>
    <div class="keys"><button aria-label="Previous step" onClick={()=>move(-1)}><ArrowLeft size={16}/></button>
      <button aria-label="Next step" onClick={()=>move(1)}><ArrowRight size={16}/></button> Move between steps
      <kbd>Esc</kbd> Dismiss</div>
    <div class="seg"><button aria-pressed={list()} onClick={()=>setList(true)}><List size={18}/>List</button>
      <button aria-pressed={!list()} onClick={()=>setList(false)}><Network size={18}/>Map</button></div>
  </footer>
}
