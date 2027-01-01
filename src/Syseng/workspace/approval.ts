export type Selection = { preset: 'human' | 'autonomous' | 'custom', points: string[] }
export type Origin = 'humanReview' | 'automatic' | 'blocked'

export function approvalPoints(schedule: string[], settings?: Selection): string[] {
  if (settings === undefined) return [...schedule]
  if (!settings || !Array.isArray(settings.points)) throw new Error('Missing review selection')
  const { preset, points } = settings
  if (preset === 'custom') {
    if (points.some(point => !schedule.includes(point)) || new Set(points).size !== points.length) {
      throw new Error('Invalid review point')
    }
    return schedule.filter(point => points.includes(point))
  }
  if (points.length) throw new Error('Presets cannot contain custom points')
  if (preset === 'human') return [...schedule]
  if (preset === 'autonomous') return schedule.filter(point => point === 'Needs' || point === 'Use cases')
  throw new Error('Unknown approval preset')
}

export function changePoint(schedule: string[], draft: Selection, name: string): Selection {
  if (!schedule.includes(name)) throw new Error('Unknown review point')
  const selected = new Set(approvalPoints(schedule, draft))
  if (selected.has(name)) selected.delete(name)
  else selected.add(name)
  return { preset: 'custom', points: schedule.filter(point => selected.has(point)) }
}

export function decisionLabel(point: string, selected: string[], origin?: Origin) {
  if (origin === 'blocked') return 'Blocked'
  if (origin === 'automatic') return 'Automatic decision'
  if (origin === 'humanReview') return 'Approved by engineer'
  return selected.includes(point) ? 'Human review' : 'Automatic'
}

// The owner supplies decisions from the active chain only. The current
// stage and its scenario agreement must also match this exact revision.
export function currentDecision(status:import('./workspace').Status|undefined,point:string){
  if(!status?.revision)return
  const vote=status.history?.findLast(d=>d.revision.stageName===point)
  if(!vote?.policyRevision||!vote.revision.fingerprint||!vote.revision.revisionKey)return
  if(point===status.stageName||point==='Scenario agreement'){
    if(vote.revision.revisionKey!==status.revision.revisionKey||vote.revision.fingerprint!==status.revision.fingerprint)return
  }else if(vote.outcome!=='accepted'&&vote.outcome!=='complete')return
  return vote
}

export function pointLabel(status:import('./workspace').Status|undefined,point:string,approvals:string[]){
  const vote=currentDecision(status,point)
  if(vote&&vote.outcome!=='accepted'&&vote.outcome!=='complete')return vote.outcome
  return decisionLabel(point,approvals,vote?.origin)
}
