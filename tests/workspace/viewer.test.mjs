import assert from 'node:assert/strict'
import test from 'node:test'
import {registerHooks} from 'node:module'
import {indexModel} from '../../src/Syseng/workspace/model.ts'
import * as diagrams from '../../src/Syseng/workspace/diagram.ts'

// Match Vite's extensionless resolution for the selection module in Node.
const hook=registerHooks({resolve(name,context,next){
  return next(name==='./diagram'?'./diagram.ts':name,context)
}})
const {modelSelection}=await import('../../src/Syseng/workspace/modelSelection.ts')
hook.deregister()

const ref=id=>({'@id':id})
const row=(id,kind,fields={})=>({...ref(id),'@type':kind,declaredName:id,...fields})
const rows=[
  row('part','PartUsage'),
  row('life','ExhibitStateUsage',{owner:ref('part'),type:ref('machine')}),
  row('run','PerformActionUsage',{owner:ref('part'),type:ref('actions')}),
  row('actions','ActionDefinition'),row('machine','StateDefinition'),
  row('idle','StateUsage',{owner:ref('machine')}),row('active','StateUsage',{owner:ref('machine')}),
  row('move','TransitionUsage',{owner:ref('machine'),source:ref('idle'),target:ref('active')}),
  row('check','VerificationCaseDefinition'),
  row('link','Dependency',{client:ref('move'),supplier:ref('check')})
]

test('a component opens its declared action and state definitions even without local wires',()=>{
  const graph=indexModel(rows)
  assert.deepEqual(diagrams.drillTargets(graph,'part').map(n=>n.id),['machine','actions'])
  assert.deepEqual(diagrams.drillTargets(graph,'move'),[])
})

test('back retraces verification to diagram and component without leaking reused IDs across imports',()=>{
  const s=modelSelection()
  s.show(indexModel(rows),'one')
  for(const id of ['part','machine','move','check','check','unknown'])s.follow(id)
  for(const id of ['move','machine','part']){
    s.back()
    assert.equal(s.element(),id)
    assert.equal(s.view(),s.model().nodes.get(id).view)
  }
  s.follow('check')
  s.show(indexModel(rows),'two','machine')
  s.back()
  assert.equal(s.element(),'machine')
  assert.equal(s.previous(),undefined)
})

test('keyboard list reaches each diagram node and separates coincident wires by identity',()=>{
  const graph=indexModel([...rows,row('retry','TransitionUsage',{owner:ref('machine'),source:ref('idle'),target:ref('active'),declaredName:'move'})])
  const scene=diagrams.diagram(graph,'machine')
  const entries=diagrams.diagramEntries(graph,scene)
  assert.deepEqual(entries.map(e=>e.wire?.id||e.node.id),['idle','active','move','retry'])
  assert.equal(new Set(entries.map(e=>e.label)).size,4)
})
