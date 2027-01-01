import type { Origin, Selection } from './approval'

export const stages = [
  { id: '1', label: 'Stakeholder needs', text: 'Identify the people affected, their problem and the outcome they need.' },
  { id: '2', label: 'Use cases', text: 'Describe who starts each interaction and what they should observe.' },
  { id: '3', label: 'Requirements', text: 'Define measurable obligations and connect them to their sources.' },
  { id: '4', label: 'Verification cases', text: 'Specify how to check each requirement and what counts as a pass.' },
  { id: '5.1', parent: 'Behaviour', label: 'Workflow order', text: 'Set the action order and alternate paths before modelling the state machine.' },
  { id: '5.2', parent: 'Behaviour', label: 'Model workflow state machine', short: 'State machine', text: 'Model when the approved workflow can start, continue, recover or stop.' },
  { id: '6', label: 'Architecture', text: 'Assign responsibilities, dependencies and state to components.' },
  { id: '7', label: 'Interfaces', text: 'Define each port, the data it carries and the direction of each exchange.' },
  { id: '8', label: 'Tech Stack proposal for Architecture', short: 'Tech stack', text: 'Select tools and technologies for the approved architecture.' },
  { id: '9', label: 'Focused analysis case', short: 'Focused analysis', text: 'Test an important design assumption against measurable criteria.' },
  { id: '10', label: 'Completed verification cases', short: 'Completed cases', text: 'Run the verification procedures and record observations against the exact model.' },
  { id: '11', label: 'Final validation', text: 'Confirm scenario terms, run simulations and compare results with the expected behaviour.' },
  { id: '13', label: 'Planning Implementation', short: 'Implementation plan', text: 'Order implementation tasks by dependency and link each to its acceptance checks.' },
  { id: '14', label: 'Implementation', text: 'Implement the validated plan and link each change to its tests and model evidence.' }
]
export const behaviour = stages.filter(stage=>stage.parent==='Behaviour')
export const stageTitle = (stage: typeof stages[number]) =>
  (stage.parent ? stage.parent+' · ' : '') + stage.id + ' · ' + stage.label
export const pointName = (stage: typeof stages[number]) => stage.id==='1'?'Needs':stage.label
export const pointsFor = (stage: typeof stages[number]) =>
  stage.id==='11' ? ['Scenario agreement',stage.label] : [pointName(stage)]
export const schedule = stages.flatMap(pointsFor)
export function stageIndex(point: string) {
  return stages.findIndex(s => s.label === point || pointsFor(s).includes(point))
}
export const displayName = (name:string) => name==='Needs'?'Stakeholder needs':name
export type Settings = { policyRevision: string, availablePoints: string[], selection: Selection }
export type Revision = { stageName: string, revisionKey: string, fingerprint: string }
export type StageDecision = {revision: Revision, policyRevision: string, origin: Origin, outcome: string}
export type Status = {
  designId: string, stageName: string, outcome: string, revision?: Revision, modelApiJson?: string,
  sourceRevision?: string, citations: string[], findings: string[], gaps: string[],
  history: StageDecision[], currentDecisions?: StageDecision[]
}
export type Trace = {elements: string[], observations: string[], citations: string[], gaps: string[], sourceRevision?: string}
let session = ''

export async function openProject(location: Location, history: History) {
  if (!location.hash) return
  const launch = location.hash.slice(1)
  history.replaceState(null, '', location.pathname)
  session = ''
  const result = await send<{session: string}>('pair', {}, launch)
  if (!result.session) throw new Error('Open a new workspace to reconnect.')
  session = result.session
}

export function call<T>(operation: string, request: object) {
  if(operation==='importModel'&&!session)throw new Error('Open the local Syseng viewer to convert .sysml sources. This tab is a layout preview.')
  return send<T>(operation, request, session)
}

async function send<T>(operation: string, request: object, token: string): Promise<T> {
  const headers: Record<string,string> = {'Content-Type':'application/json'}
  if (token) headers.Authorization = 'Bearer ' + token
  const response = await fetch('/api/' + operation, {
    method: 'POST',
    headers,
    body: JSON.stringify(request),
    credentials: 'same-origin',
    redirect: 'error'
  })
  if (!response.headers.get('content-type')?.includes('application/json')) {
    throw new Error('Open this project from the Syseng workspace command to connect to the broker.')
  }
  const data = await response.json()
  if (!response.ok) throw new Error(data.reason || 'The request failed. Refresh the project and retry.')
  return data
}


export async function readWorkspace(designId:string){
  const {modelApiJson,...status}=await call<Status>('readWorkspace',{designId})
  if(!designId||status.designId!==designId||!status.revision?.revisionKey||!status.revision.fingerprint||
    !status.stageName||status.revision.stageName!==status.stageName){
    throw new Error('The reply does not match this design. Reopen the project.')
  }
  return {status,modelApiJson}
}
