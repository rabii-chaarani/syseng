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
