import {For,Show} from 'solid-js'
import {ArrowLeft,ArrowRight,Box,ChevronsRight,ChevronLeft,ChevronRight,CodeXml,GitBranch,List,Network,FolderOpen,Layers,Route,Waypoints,RefreshCw,Search,SlidersHorizontal} from 'lucide-solid'
import type {Navigation} from './navigation'
import {receive,type Project} from './project'
import type {Reviews} from './settings'
import {call,type Status} from './workspace'

const views=[
  {name:'Architecture',icon:Box},{name:'Behaviour',icon:Waypoints},
  {name:'Related',icon:Layers},{name:'Stages',icon:Route}
] as const

export function Sidebar(props:{nav:Navigation,project:Project,reviews:Reviews}){
  const {setCollapsed,open}=props.nav
  const {choose,view}=props.project
  const {mode,approvals}=props.reviews
  return <aside>
    <div class="brand"><ChevronsRight size={32} strokeWidth={3}/><span>syseng</span>
      <button class="icon collapse" aria-label="Collapse sidebar" onClick={()=>setCollapsed(true)}><ChevronLeft size={18}/></button>
    </div>
    <h2>Model</h2>
    <nav aria-label="Model navigation">
      <h3>Views</h3>
      <For each={views}>{item=>
        <button aria-pressed={view()===item.name} onClick={()=>choose(item.name)}><item.icon/>{item.name==='Related'?'Linked elements':item.name}</button>
      }</For>
      <h3>Project</h3>
      <button onClick={()=>open('start')}><CodeXml/>Model from code<small>UC14</small></button>
      <button onClick={()=>open('trace')}><GitBranch/>Traceability<small>UC09</small></button>
      <button onClick={()=>open('settings')}><SlidersHorizontal/>Approval points</button>
    </nav>
    <button class="policy" onClick={()=>open('settings')}><span>{mode()}</span>
    <small>{approvals().length===1?'1 review point':approvals().length? approvals().length+' review points':'No approvals'}</small><ChevronRight size={17}/></button>
  </aside>
}

export function Header(props:{nav:Navigation,project:Project}){
  const {setCollapsed,open}=props.nav
  const {title,view,status,busy,request,fileName,load}=props.project
  let input!:HTMLInputElement,folder!:HTMLInputElement
  function picked(field:HTMLInputElement,isFolder:boolean){
    const files=Array.from(field.files??[])
    field.value=''
    if(files.length)load(files,isFolder)
  }
  const refresh=()=>request(async()=>{
    const next=await call<Status>('readWorkspace',{designId:status()?.designId})
    receive(props.project,props.nav,next)
  })
  return <header>
    <div class="bread"><button class="icon expand" aria-label="Expand sidebar" onClick={()=>setCollapsed(false)}><ChevronRight size={18}/></button>
      Syseng<span>/</span>{view()==='Related'?'Linked elements':view()}
    </div>
    <div class="open-model">
      <input hidden type="file" accept=".sysml,.json" multiple ref={input} onChange={e=>picked(e.currentTarget,false)}/>
      <input hidden type="file" multiple ref={el=>{folder=el;el.setAttribute('webkitdirectory','')}} onChange={e=>picked(e.currentTarget,true)}/>
      <button class="start" disabled={busy()} onClick={()=>input.click()}><FolderOpen size={18}/>Open files</button>
      <button class="start" disabled={busy()} onClick={()=>folder.click()}>Open folder</button>
    </div>
    <div class="heading">
      <h1>{view()==='Stages'?title()||'Design stages':fileName().replace(/\.json$/i,'')||'Model viewer'}</h1>
      <Show when={view()==='Stages'}><p>{status()?.stageName||'Workflow order'}</p></Show>
    </div>
    <Show when={view()==='Stages'}>
      <button class="find" onClick={()=>open('search')}><Search size={19}/> Find step <kbd>{navigator.platform.includes('Mac')?'⌘':'Ctrl'} K</kbd></button>
      <Show when={status()}><button class="start" disabled={busy()} onClick={refresh}><RefreshCw size={16}/>Refresh</button></Show>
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
