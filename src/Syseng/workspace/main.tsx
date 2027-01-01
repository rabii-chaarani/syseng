import { createMemo, createSignal, For, onCleanup, onMount, Show } from 'solid-js'
import { render } from 'solid-js/web'
import { ArrowLeft, ArrowRight, Box, ChevronsRight, ChevronLeft, ChevronRight, CodeXml, GitBranch, List, Network, Plus, RefreshCw, Search, SlidersHorizontal, X } from 'lucide-solid'
import { createTheme, ThemeProvider } from '@suid/material/styles'
import Button from '@suid/material/Button'
import ApprovalEditor from './ApprovalEditor'
import Workflow from './Workflow'
import { approvalPoints, type Selection } from './approval'
import { call, openProject, displayName, pointsFor, schedule, stageIndex, stageTitle, stages, type Settings, type Status, type Trace } from './workspace'
import './style.css'

type Panel = 'settings'|'start'|'trace'|'step'|'search'|''
const theme = createTheme({palette:{mode:'dark',primary:{main:'#f5f5f6'}},typography:{fontFamily:'inherit',button:{textTransform:'none'}}})
const starts = [
  {name:'Design a system',code:'UC01',icon:Box},
  {name:'Model from code',code:'UC14',icon:CodeXml}
]
function Workspace() {
  const [journey, setJourney]=createSignal(0)
  const [selected, setSelected]=createSignal(0)
  const [status, setStatus]=createSignal<Status>()
  const [settings,setSettings]=createSignal<Settings>({policyRevision:'',availablePoints:schedule,selection:{preset:'human',points:[]}})
  const [canEdit,setCanEdit]=createSignal(false)
  const [loadingSettings,setLoadingSettings]=createSignal(true)
  const [panel,setPanel]=createSignal<Panel>('')
  const [filter,setFilter]=createSignal('')
  const [collapsed,setCollapsed]=createSignal(false)
  const [list,setList]=createSignal(window.matchMedia('(max-width: 840px)').matches)
  const [notice,setNotice]=createSignal('')
  const [error,setError]=createSignal('')
  const [busy,setBusy]=createSignal(false)
  const [trace,setTrace]=createSignal<Trace>()
  const [title,setTitle]=createSignal('')
  const inputs = new Map<string,string>()
  function remember(el: HTMLInputElement|HTMLTextAreaElement) {
    if (inputs.has(el.name)) el.value=inputs.get(el.name)!
    el.oninput=()=>inputs.set(el.name,el.value)
  }
  const approvals=createMemo(()=>approvalPoints(settings().availablePoints,settings().selection))
  let dialog!:HTMLDialogElement
  let focus:HTMLElement|null = null
  let returnToStart=false
  const mode=()=>({human:'Human approval',autonomous:'Autonomous',custom:'Custom'})[settings().selection.preset]
  const open=(kind:Panel)=>{
    if (!dialog.open) focus=document.activeElement as HTMLElement
    returnToStart=panel()==='start' && kind==='settings'
    setPanel(kind);setError('');setFilter('');setTrace(undefined)
    if (!dialog.open) dialog.showModal()
    dialog.querySelector<HTMLElement>('input:not([type=checkbox]),textarea')?.focus()
  }
  const close=()=>{
    if (panel()==='settings' && returnToStart) { open('start'); return }
    dialog.close();setPanel('');setError('');focus?.focus()
  }
  function select(index:number){
    setSelected(index)
    if(index>=0) queueMicrotask(()=>document.querySelector<HTMLElement>('.node.active,.stage-list button[aria-pressed=true]')?.scrollIntoView({block:'nearest',inline:'nearest'}))
  }
  const move=(offset:number)=>select((Math.max(selected(),0)+offset+stages.length)%stages.length)
  const key=(e:KeyboardEvent)=>{
    if(dialog.open)return
    if(e.key==='ArrowLeft'||e.key==='ArrowRight'){
      if((e.target as HTMLElement)?.closest('input,textarea,.seg'))return
      e.preventDefault();move(e.key==='ArrowLeft'?-1:1)
    }
    if(e.key==='Escape')select(-1)
    if((e.metaKey||e.ctrlKey)&&e.key.toLowerCase()==='k'){e.preventDefault();open('search')}
  }
  function applySettings(next:Settings){
    approvalPoints(next.availablePoints,next.selection)
    setSettings(next)
  }
  async function loadSettings() {
    const result=await call<{settings:Settings,canEdit:boolean}>('readApprovalPoints',{})
    applySettings(result.settings)
    setCanEdit(result.canEdit===true)
    setNotice(result.canEdit ? '' : 'Connected · Approval settings are read-only')
  }
  onMount(()=>{
    window.addEventListener('keydown',key)
    openProject(window.location,window.history).then(loadSettings).catch(e=>setNotice(e.message)).finally(()=>setLoadingSettings(false))
  })
  onCleanup(()=>window.removeEventListener('keydown',key))
  async function save(selection:Selection,expectedRevision:string){
    if (!canEdit() || !expectedRevision || expectedRevision!==settings().policyRevision) throw new Error('Settings changed. Reopen approval points.')
    setBusy(true)
    try {
      const result=await call<{settings:Settings}>('replaceApprovalPoints',{selection,expectedRevision})
      applySettings(result.settings)
    } catch (reason) {
      await loadSettings().catch(()=>{})
      setError((reason as Error).message)
      throw reason
    } finally { setBusy(false) }
    close()
    setNotice(approvals().length ? 'Review settings saved.' : 'No approvals required. Checks and simulation remain enabled.')
  }
  async function request(fn:()=>Promise<void>){
    if(busy())return
    setBusy(true);setError('')
    try { await fn() }catch(e){setError((e as Error).message)}finally{setBusy(false)}
  }
  function receive(next:Status){
    if (!next.designId) throw new Error(next.findings?.[0] || next.gaps?.[0] || 'The project could not be opened. Check the input and retry.')
    setStatus(next)
    const at=stageIndex(next.stageName)
    if(at>=0)select(at)
    setNotice(next.findings?.[0]||next.gaps?.[0]||next.outcome)
  }
  function start(form:HTMLFormElement){
    const data=new FormData(form)
    const value=(key:string)=>String(data.get(key)||'').trim()
    const code=journey()===1
    request(async()=>{
      const next=code?await call<Status>('startExamination',{repository:{snapshotKey:value('revision')},scope:value('scope'),intent:[value('intent')].filter(Boolean)}):
        await call<Status>('startDesign',{problem:value('problem'),answers:[value('answers')].filter(Boolean)})
      receive(next)
      inputs.clear()
      setTitle(value(code?'scope':'problem'))
      close()
    })
  }
  function lookup(elementId:string){
    const current=status()
    if(!current?.revision){setError('Start a design or open a codebase model first.');return}
    request(async()=>{ setTrace(await call<Trace>('traceModel',{designId:current.designId,revision:current.revision,elementId})) })
  }
  return <div class="shell" classList={{collapsed:collapsed()}}>
    <aside>
      <div class="brand"><ChevronsRight size={32} strokeWidth={3}/><span>syseng</span>
        <button class="icon collapse" aria-label="Collapse sidebar" onClick={()=>setCollapsed(true)}><ChevronLeft size={18}/></button>
      </div>
      <h2>Workflows</h2>
      <nav aria-label="Workflows">
        <h3>Modelling</h3>
        <For each={starts}>{(item,i)=>
          <button aria-pressed={journey()===i()} onClick={()=>{
            if(i()!==journey()){setJourney(i());setStatus(undefined);setTitle('');select(0);setNotice('');setError('')}
            open('start')
          }}><item.icon/>{item.name}<small>{item.code}</small></button>
        }</For>
        <h3>Review</h3>
        <button onClick={()=>open('trace')}><GitBranch/>Traceability<small>UC09</small></button>
        <button onClick={()=>open('settings')}><SlidersHorizontal/>Approval points</button>
      </nav>
      <button class="policy" onClick={()=>open('settings')}><span>{mode()}</span>
      <small>{approvals().length? approvals().length+' review points':'No approvals'}</small><ChevronRight size={17}/></button>
    </aside>
    <main>
      <header>
        <div class="bread"><button class="icon expand" aria-label="Expand sidebar" onClick={()=>setCollapsed(false)}><ChevronRight size={18}/></button>
          Syseng<span>/</span>Workflows
        </div>
        <button class="find" onClick={()=>open('search')}><Search size={19}/> Find step <kbd>{navigator.platform.includes('Mac')?'⌘':'Ctrl'} K</kbd></button>
        <div class="heading">
          <h1>{title()||starts[journey()].name}</h1>
          <p>{starts[journey()].code} <span>·</span> {status()?.stageName||'New project'}</p>
        </div>
        <Show when={status()} fallback={<button class="start" onClick={()=>open('start')}><Plus size={18}/>{journey()?'Select codebase':'Start design'}</button>}>
          <button class="start" disabled={busy()} onClick={()=>request(async()=>receive(await call<Status>('readWorkspace',{designId:status()?.designId})))}><RefreshCw size={16}/>Refresh</button>
        </Show>
      </header>
      <div class="feedback" role="status">{busy()?'Working…':!panel()&&error()||notice()}</div>
      <Workflow selected={selected()} select={select} approvals={approvals()} status={status()} list={list()} inspect={()=>open('step')}/>
      <footer>
        <div class="legend"><span>Workflow order</span></div>
        <div class="keys"><button aria-label="Previous step" onClick={()=>move(-1)}><ArrowLeft size={16}/></button>
          <button aria-label="Next step" onClick={()=>move(1)}><ArrowRight size={16}/></button> Move between steps
          <kbd>Esc</kbd> Dismiss</div>
        <div class="seg"><button aria-pressed={list()} onClick={()=>setList(true)}><List size={18}/>List</button>
          <button aria-pressed={!list()} onClick={()=>setList(false)}><Network size={18}/>Map</button></div>
      </footer>
    </main>
    <dialog ref={dialog} aria-labelledby="panel-title" onCancel={e=>{e.preventDefault();if(!busy())close()}}>
      <button class="icon dismiss" aria-label="Close" disabled={busy()} onClick={close}><X size={20}/></button>
      <Show when={panel()==='settings'}>
        <Show keyed when={!loadingSettings() && settings()} fallback={<h2 id="panel-title" role="status">Loading approval points…</h2>}>
          {current=><ApprovalEditor editable={canEdit()} current={current} save={save} dismiss={close}/>}
        </Show>
      </Show>
      <Show when={panel()==='start'}>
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
      </Show>
      <Show when={panel()==='search'}>
        <h2 id="panel-title">Find step</h2>
        <input type="search" aria-label="Step name" value={filter()} onInput={e=>setFilter(e.currentTarget.value)} placeholder="Search workflow"/>
        <For each={stages.filter(item=>(stageTitle(item)+' '+pointsFor(item).join(' ')).toLowerCase().includes(filter().toLowerCase()))} fallback={<p>No matching steps</p>}>
          {item=><button class="result" onClick={()=>{select(stages.indexOf(item));close()}}>{stageTitle(item)}<ChevronRight size={17}/></button>}
        </For>
      </Show>
      <Show when={panel()==='step'||panel()==='trace'}>
        <h2 id="panel-title">{panel()==='trace'?'Traceability':stageTitle(stages[selected()])}</h2>
        <Show when={panel()==='step'}><p>{stages[selected()]?.text}</p>
          <For each={pointsFor(stages[selected()])}>{name=>
            <div class="review-row"><span>{displayName(name)}</span><span>{approvals().includes(name)?'Human review':'Automatic'}</span></div>
          }</For></Show>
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
      </Show>
      <div role="alert">{error()}</div>
    </dialog>
  </div>
}
render(()=><ThemeProvider theme={theme}><Workspace/></ThemeProvider>,document.getElementById('root')!)
