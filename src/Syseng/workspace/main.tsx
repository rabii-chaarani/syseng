import {createEffect,Show} from 'solid-js'
import {render} from 'solid-js/web'
import {X} from 'lucide-solid'
import {createTheme,ThemeProvider} from '@suid/material/styles'
import ApprovalEditor from './ApprovalEditor'
import ModelViewer from './ModelViewer'
import Workflow from './Workflow'
import {Header,Sidebar,Footer} from './Frame'
import {SearchPanel,StartPanel,TracePanel} from './ProjectPanels'
import {createNavigation,type Navigation} from './navigation'
import {createProject,type Project} from './project'
import {createSettings,type Reviews} from './settings'
import './style.css'

const theme = createTheme({palette:{mode:'dark',primary:{main:'#f5f5f6'}},typography:{fontFamily:'inherit',button:{textTransform:'none'}}})

function Workspace() {
  const project=createProject()
  const nav=createNavigation(()=>project.view())
  const reviews=createSettings(project,nav)
  return <div class="shell" classList={{collapsed:nav.collapsed()}}>
    <Sidebar nav={nav} project={project} reviews={reviews}/>
    <main>
      <Header nav={nav} project={project}/>
      <div class="feedback" role="status">{project.busy()?project.progress()||'Working…':!nav.panel()&&project.error()||project.notice()}</div>
      <Show when={project.view()==='Stages'} fallback={<ModelViewer project={project}/>}>
      <Workflow selected={nav.selected()} select={nav.select} approvals={reviews.approvals()} status={project.status()} list={nav.list()} inspect={()=>nav.open('step')}/>
      <Footer nav={nav}/>
      </Show>
    </main>
    <Panels nav={nav} project={project} reviews={reviews}/>
  </div>
}

function Panels(props:{nav:Navigation,project:Project,reviews:Reviews}){
  const {nav,project,reviews}=props
  const {close,panel}=nav
  const {busy,error}=project
  createEffect(()=>{panel();project.setError('')})
  return <dialog ref={nav.bind} aria-labelledby="panel-title" onCancel={e=>{e.preventDefault();if(!busy())close()}}>
    <button class="icon dismiss" aria-label="Close" disabled={busy()} onClick={close}><X size={20}/></button>
    <Show when={panel()==='settings'}>
      <Show keyed when={!reviews.loading() && reviews.settings()} fallback={<h2 id="panel-title" role="status">Loading approval points…</h2>}>
        {current=><ApprovalEditor busy={busy()} editable={reviews.canEdit()} current={current} save={reviews.save} dismiss={close}/>}
      </Show>
    </Show>
    <Show when={panel()==='start'}><StartPanel nav={nav} project={project} approvals={reviews.approvals}/></Show>
    <Show when={panel()==='search'}><SearchPanel nav={nav}/></Show>
    <Show when={panel()==='step'||panel()==='trace'}><TracePanel canTrace={reviews.canTrace()} nav={nav} project={project} approvals={reviews.approvals}/></Show>
    <div role="alert">{error()}</div>
  </dialog>
}

render(()=><ThemeProvider theme={theme}><Workspace/></ThemeProvider>,document.getElementById('root')!)
