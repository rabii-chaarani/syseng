import test from 'node:test'
import assert from 'node:assert/strict'
import {indexModel, tracePaths, searchModel, followCurrent} from '../../src/Syseng/workspace/model.ts'

const ref=id=>({'@id':id})
const row=(id,kind,fields={})=>({...ref(id),'@type':kind,declaredName:id,...fields})
const rows=[
  row('need','ConcernDefinition'),row('case','UseCaseDefinition'),
  row('req','RequirementUsage',{declaredShortName:'R-01'}),
  row('needTrace','Dependency',{client:ref('case'),supplier:ref('need')}),
  row('reqTrace','Dependency',{client:ref('req'),supplier:ref('case')}),
  row('unknown','Dependency',{client:ref('req'),supplier:ref('missing')}),
  row('claim','SatisfyRequirementUsage',{subject:ref('part'),references:ref('req')}),
  row('part','PartUsage',{type:ref('root')}),row('root','PartDefinition'),
  row('perform','PerformActionUsage',{owner:ref('part'),type:ref('workflow')}),
  row('workflow','ActionDefinition'),row('machine','StateDefinition'),
  row('life','ExhibitStateUsage',{owner:ref('part'),type:ref('machine')}),
  row('check','VerificationCaseDefinition'),row('obj','RequirementUsage',{owner:ref('check')}),
  row('local','RequirementUsage',{owner:ref('obj'),references:ref('req')}),
  row('verify','RequirementVerificationMembership',{owner:ref('obj'),target:ref('local')}),
  row('other','PartDefinition',{declaredName:'root',qualifiedName:'Other::root'}),
  row('unrelated','RequirementUsage',{owner:ref('root')}),
  row('reverse','Dependency',{client:ref('case'),supplier:ref('req')})
]

test('model traces preserve declared paths both ways and stop at unrelated neighbours',()=>{
  const graph=indexModel(rows)
  const paths=id=>tracePaths(graph,id).map(path=>path.map(n=>n.id).join('/'))
  for(const chain of ['need/case/req/part/perform/workflow','need/case/req/part/life/machine','need/case/req/part/root','need/case/req/check']){
    const ids=chain.split('/')
    assert.ok(paths(ids[0]).includes(chain))
    assert.ok(paths(ids.at(-1)).includes(ids.reverse().join('/')))
  }
  assert.ok(paths('need').every(p=>!p.includes('other')&&!p.includes('unrelated')&&!p.includes('missing')))
  assert.ok(graph.links.get('req').some(l=>l.to==='missing'))
  assert.ok(paths('req').every(p=>new Set(p.split('/')).size===p.split('/').length))
})

test('short IDs and ambiguous names remain selectable only within the current graph',()=>{
  const graph=indexModel(rows)
  assert.deepEqual(searchModel(graph,'r-01').map(n=>n.id),['req'])
  assert.deepEqual(searchModel(graph,'root').map(n=>n.id),['root','other'])
  const visited=[]
  const go=node=>followCurrent(graph,node,id=>visited.push(id))
  go(indexModel(rows).nodes.get('req'))
  go(graph.nodes.get('missing'))
  go(graph.nodes.get('req'))
  assert.deepEqual(visited,['req'])
})

test('a negated claim or coincidental relationship name never supplies a positive trace',()=>{
  const graph=indexModel([...rows,
    row('negative','SatisfyRequirementUsage',{subject:ref('other'),references:ref('req'),isNegated:true}),
    row('deceptive','ConnectionUsage',{declaredName:'satisfies',source:ref('other'),target:ref('req')})
  ])
  assert.ok(!graph.links.get('other').some(link=>link.label==='satisfies'))
  assert.ok(!tracePaths(graph,'req').some(path=>path.at(-1).id==='other'))
})

test('a transition dependency links its verification case to its state machine',()=>{
  const graph=indexModel([
    row('machine','StateDefinition'),row('transition','TransitionUsage',{owner:ref('machine')}),
    row('case','VerificationCaseDefinition'),row('d','Dependency',{client:ref('transition'),supplier:ref('case')})
  ])
  for(const [from,to] of [['case','machine'],['machine','case']])
    assert.ok(tracePaths(graph,from).some(path=>path.at(-1).id===to))
})
