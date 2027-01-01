import {createMemo,createSignal,onMount} from 'solid-js'
import {approvalPoints,type Selection} from './approval'
import {call,openProject,schedule,type Settings} from './workspace'
import type {Project} from './project'
import type {Navigation} from './navigation'

export function createSettings(project:Project,nav:Navigation) {
  const [settings,setSettings]=createSignal<Settings>({policyRevision:'',availablePoints:schedule,selection:{preset:'human',points:[]}})
  const [canTrace,setCanTrace]=createSignal(false)
  const [canEdit,setCanEdit]=createSignal(false)
  const [loading,setLoading]=createSignal(true)
  const approvals=createMemo(()=>approvalPoints(settings().availablePoints,settings().selection))
  const mode=()=>({human:'Human approval',autonomous:'Autonomous',custom:'Custom'})[settings().selection.preset]
  async function load(){
    const result=await call<{settings:Settings,canEdit:boolean,canTrace:boolean,designId?:string,snapshotId?:string,scope?:string}>('readApprovalPoints',{})
    approvalPoints(result.settings.availablePoints,result.settings.selection)
    setSettings(result.settings)
    if(project.repository().pin!==result.snapshotId)project.setExamination(undefined)
    project.setRepository({pin:result.snapshotId||'',scope:result.scope||''})
    project.setDesignId(result.designId||'')
    setCanTrace(result.canTrace===true)
    setCanEdit(result.canEdit===true)
    project.setNotice(!result.settings.policyRevision?'Local viewer · Approval presets are previews':result.canEdit?'':'Connected · Approval settings are read-only')
  }
  onMount(()=>{openProject(window.location,window.history).then(load).then(()=>{if(project.designId())return project.refresh(nav)})
    .catch(e=>project.setNotice(e.message)).finally(()=>setLoading(false))})
  const save=(selection:Selection,expectedRevision:string)=>project.request(async()=>{
    if(!canEdit() || !expectedRevision || expectedRevision!==settings().policyRevision)throw new Error('Settings changed. Reopen approval points.')
    const loaded=!!project.status()
    if(loaded){
      project.setStatus(undefined)
      project.closeModel()
      project.setNotice('')
    }
    const next=await replaceSettings(selection,expectedRevision,load)
    setSettings(next)
    nav.close()
    if(loaded)return project.reloadDesign(nav)
    project.setNotice(approvals().length?'Review settings saved.':'No approvals required. Checks and simulation remain enabled.')
  })
  return {settings,canEdit,canTrace,loading,approvals,mode,save}
}

async function replaceSettings(selection:Selection,expectedRevision:string,refresh:()=>Promise<void>) {
  try{
    const result=await call<{settings:Settings}>('replaceApprovalPoints',{selection,expectedRevision})
    approvalPoints(result.settings.availablePoints,result.settings.selection)
    return result.settings
  }catch(reason){
    await refresh().catch(()=>{})
    throw reason
  }
}
export type Reviews=ReturnType<typeof createSettings>
