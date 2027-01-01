import test from 'node:test'
import assert from 'node:assert/strict'
import {indexModel} from '../../src/Syseng/workspace/model.ts'
import {diagram} from '../../src/Syseng/workspace/diagram.ts'

const ref=id=>({'@id':id})
const item=(id,kind,owner,fields={})=>({...ref(id),'@type':kind,declaredName:id,owner:ref(owner),...fields})
const flow=(id,source,target,kind='SuccessionAsUsage')=>({...ref(id),'@type':kind,owner:ref('run'),source:[ref(source)],target:[ref(target)]})

test('component map resolves chained ports to parts and preserves parallel connections',()=>{
 const graph=indexModel([
   item('system','PartDefinition','pkg'),item('left','PartUsage','system'),item('right','PartUsage','system'),
   item('out','PortUsage','left'),item('in','PortUsage','right'),
   ...['left','out','right','in'].map((target,i)=>flow('relation'+i,i<2?'c1':'c2',target,'FeatureChaining')),
   ...['wire','other'].map(id=>({...flow(id,'c1','c2','ConnectionUsage'),owner:ref('system'),declaredName:id}))
 ])
 const map=diagram(graph,'system')
 assert.deepEqual(map.nodes.map(n=>n.id).sort(),['left','right'])
 assert.deepEqual(map.edges.map(e=>[e.from,e.to,e.id]),[['left','right','wire'],['left','right','other']])
 assert.match(map.edges[0].label,/out.*in/)
})

test('action order follows directed successions with branches and retries independent of declaration order',()=>{
 const graph=indexModel([item('run','ActionDefinition','pkg'),
   ...['finish','review','draft','revise'].map(id=>item(id,'ActionUsage','run')),
   flow('a','draft','review'),flow('b','review','finish'),flow('c','review','revise'),flow('d','revise','review')])
 const seq=diagram(graph,'run')
 const x=id=>seq.nodes.find(n=>n.id===id).x
 assert.ok(x('draft')<x('review')&&x('review')<x('finish'))
 assert.equal(x('finish'),x('revise'))
 assert.equal(seq.edges.length,4)
 assert.equal(new Set(seq.nodes.map(n=>n.x+','+n.y)).size,4)
 assert.deepEqual(diagram(graph,'review').nodes,seq.nodes)
})

test('state machines keep their label and component ports are reachable on the map',()=>{
 const graph=indexModel([
   item('system','PartDefinition','pkg'),item('part','PartUsage','system'),item('port','PortUsage','system'),
   item('machine','StateDefinition','pkg'),item('idle','StateUsage','machine'),item('run','StateUsage','machine'),
   {...flow('move','idle','run','TransitionUsage'),owner:ref('machine')}
 ])
 assert.equal(diagram(graph,'idle').title,'State machine')
 assert.deepEqual(diagram(graph,'machine').edges.map(e=>[e.from,e.to]),[['idle','run']])
 assert.deepEqual(diagram(graph,'system').nodes.map(n=>n.id).sort(),['part','port'])
})
