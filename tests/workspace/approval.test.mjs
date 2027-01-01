import test from 'node:test'
import assert from 'node:assert/strict'
import { approvalPoints, changePoint, decisionLabel } from '../../src/Syseng/workspace/approval.ts'

const sample = ['Needs','Use cases','Architecture','Scenario agreement','Final validation']

test('only an explicit empty selection removes all reviews',()=>{
  assert.deepEqual(approvalPoints(sample),sample)
  assert.deepEqual(approvalPoints(sample,{preset:'human', points:[]}),sample)
  assert.deepEqual(approvalPoints(sample,{preset:'autonomous', points:[]}),sample.slice(0,2))
  assert.deepEqual(approvalPoints(sample,{preset:'custom', points:[]}),[])
  for (const invalid of [null, {}, {preset:'custom'}, {preset:'custom',points:['Other']}, {preset:'custom',points:['Needs','Needs']}, {preset:'automatic',points:[]}, {preset:'autonomous',points:['Architecture']}]) {
    assert.throws(()=>approvalPoints(sample,invalid))
  }
})

test('the engineer can pick any subset in schedule order without modifying the saved policy',()=>{
  const saved={preset:'custom',points:[]}
  for(let mask=0;mask<32;mask++){
    let draft=saved
    for(const [i,name] of sample.entries()){
      if (mask & (1 << i)) draft=changePoint(sample,draft,name)
    }
    const chosen=sample.filter((_,i)=>mask & (1<<i))
    assert.deepEqual(approvalPoints(sample,draft),chosen)
    for (const name of chosen) draft=changePoint(sample,draft,name)
    assert.deepEqual(draft,saved)
  }
  assert.deepEqual(saved.points,[])
  assert.throws(()=>changePoint(sample,saved,'Missing'))
})

test('map and list preserve the recorded decision after settings change',()=>{
  assert.equal(decisionLabel('Needs', [], 'humanReview'), 'Approved by engineer')
  assert.equal(decisionLabel('Needs', sample, 'automatic'), 'Automatic decision')
  assert.equal(decisionLabel('Needs', [], 'blocked'), 'Blocked')
  assert.equal(decisionLabel('Needs', sample), 'Human review')
  assert.equal(decisionLabel('Needs', []), 'Automatic')
})

import { schedule, stages, stageIndex } from '../../src/Syseng/workspace/workspace.ts'

test('each decision has its own selection and a corresponding map step',()=>{
  assert.deepEqual(stages.map(s=>s.label), [
    'Stakeholder needs','Use cases','Requirements','Verification cases',
    'Workflow order','Model workflow state machine','Architecture','Interfaces',
    'Tech Stack proposal for Architecture','Focused analysis case',
    'Completed verification cases','Final validation','Planning Implementation','Implementation'
  ])
  assert.equal(stages.length,14)
  assert.equal(stageIndex('Workflow order')+1,stageIndex('Model workflow state machine'))
  assert.equal(stageIndex('Final validation'),11)
  assert.equal(stageIndex('Scenario agreement'),11)
  assert.equal(stageIndex('Architecture'),6)
  assert.deepEqual(approvalPoints(schedule,{preset:'autonomous',points:[]}), ['Needs','Use cases'])
  assert.deepEqual(approvalPoints(schedule,{preset:'custom',points:['Architecture']}),['Architecture'])
  assert.deepEqual(approvalPoints(schedule,{preset:'custom',points:[]}),[])
  assert.equal(stageIndex('Unknown'),-1)
  for(const point of schedule) assert.ok(stageIndex(point)>=0)
})

test('Behaviour groups only 5.1 and 5.2, preserving separate selections',()=>{
  const behaviour=stages.filter(stage=>stage.parent==='Behaviour')
  assert.deepEqual(behaviour.map(stage=>stage.id),['5.1','5.2'])
  for(const {label} of behaviour){
    assert.deepEqual(approvalPoints(schedule,{preset:'custom',points:[label]}),[label])
  }
})

test('current decision labels require matching revision evidence for the selected point',async()=>{
  const {currentDecision}=await import('../../src/Syseng/workspace/approval.ts')
  const row={origin:'automatic',policyRevision:'p1',outcome:'accepted',revision:{stageName:'Needs',revisionKey:'r1',fingerprint:'f1'}}
  const next={revision:{...row.revision,revisionKey:'r2'},stageName:'Needs',history:[row]}
  assert.equal(currentDecision(next,'Needs'),undefined)
  assert.equal(currentDecision({...next,revision:row.revision},'Needs'),row)
  assert.equal(currentDecision({...next,stageName:'Requirements',revision:{...next.revision,stageName:'Requirements'}},'Needs'),row)
  assert.equal(currentDecision({...next,history:[{...row,outcome:'rejected'}]},'Needs'),undefined)
  const terms={...row,revision:{...row.revision,stageName:'Scenario agreement'}}
  const result={...row,revision:{...row.revision,stageName:'Final validation'},outcome:'complete'}
  const end={revision:result.revision,stageName:'Final validation',history:[terms,result]}
  assert.equal(currentDecision(end,'Scenario agreement'),terms)
  assert.equal(currentDecision({...end,revision:{...result.revision,fingerprint:'changed'}},'Scenario agreement'),undefined)
  assert.equal(currentDecision(end,'Final validation'),result)
})
