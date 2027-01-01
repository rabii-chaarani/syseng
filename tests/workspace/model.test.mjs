import test from 'node:test'
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {fileURLToPath} from 'node:url'
import {readFileSync} from 'node:fs'
import {indexModel} from '../../src/Syseng/workspace/model.ts'

test('the GUI cannot initiate a design',()=>{
  for(const file of ['Frame.tsx','ProjectPanels.tsx','project.ts']){
    assert.doesNotMatch(readFileSync(new URL('../../src/Syseng/workspace/'+file,import.meta.url),'utf8'),/startDesign|Start design|name="problem"/)
  }
})

test('model identity, reverse navigation, missing links and distinct views',()=>{
  const rows=[
    {'@id':'a','@type':'PartDefinition',declaredName:'Controller'},
    {'@id':'b','@type':'PartUsage',declaredName:'Controller',type:[{'@id':'a'}]},
    {'@id':'p','@type':'PortUsage',declaredName:'alarm',owner:{'@id':'a'}},
    {'@id':'s','@type':'StateUsage',declaredName:'On',owner:{'@id':'a'}},
    {'@id':'off','@type':'StateUsage',declaredName:'Off'},
    {'@id':'t','@type':'TransitionUsage',source:[{'@id':'s'}],target:[{'@id':'off'}]},
    {'@id':'d','@type':'Dependency',client:[{'@id':'p'}],supplier:[{'@id':'unknown'}]}
  ]
  const graph=indexModel(rows)
  assert.equal(graph.nodes.get('p').view,'Architecture')
  assert.equal(graph.nodes.get('s').view,'Behaviour')
  assert.equal(graph.nodes.get('a').name,graph.nodes.get('b').name)
  assert.ok(graph.links.get('a').some(l=>l.to==='s'))
  assert.ok(graph.links.get('s').some(l=>l.from==='a'))
  assert.ok(graph.links.get('s').some(l=>l.to==='off'))
  assert.ok(graph.links.get('p').some(l=>l.to==='unknown'))
  assert.equal(graph.nodes.has('unknown'),false)
  for(const invalid of [null,{},[],[{}],[...rows,rows[0]]])assert.throws(()=>indexModel(invalid))
})

test('resolved countdown connects structure, behaviour, needs and verification',{skip:!process.env.SYSML},()=>{
  const path=fileURLToPath(new URL('../model/uc01open/testdata/countdown/timer.sysml',import.meta.url))
  const json=execFileSync(process.env.SYSML,['-no-record-cache','-convert','api-json',path],{maxBuffer:4000000})
  const {links,nodes}=indexModel(JSON.parse(json))
  const first=links.get('Countdown__exercise__firstTick')
  assert.ok(first.some(l=>nodes.get(l.from)?.path==='Actions::Action::start'))
  assert.ok(![...nodes.values()].some(n=>n.name==='laterOccurrence'))
  assert.ok(links.get('Countdown__VerifyExpiry').some(l=>l.label==='verifies'&&l.to==='Countdown__alertOnce'))
  for(const [a,b] of [['timer','alertOnce'],['alertOnce','TimeAnActivity'],['TimeAnActivity','NoticeExpiry'],['Tick','VerifyExpiry'],['exercise__firstTick','exercise__secondTick'],['Timer__alert','Alarm']]){
    const from='Countdown__'+a,to='Countdown__'+b
    assert.ok(links.get(from).some(l=>l.to===to),a+' → '+b)
    assert.ok(links.get(to).some(l=>l.from===from),b+' ← '+a)
  }
})

test('a component exposes its state machine and transition from the resolved model',{skip:!process.env.SYSML},()=>{
  const path=fileURLToPath(new URL('./control.sysml',import.meta.url))
  const json=execFileSync(process.env.SYSML,['-no-record-cache','-convert','api-json',path])
  const {nodes,links}=indexModel(JSON.parse(json))
  const panel='Control__Panel',mode=panel+'__mode',idle=mode+'__idle',active=mode+'__running'
  assert.equal(nodes.get(mode).view,'Behaviour')
  assert.ok(links.get(panel).some(l=>l.to===mode))
  assert.ok(links.get(idle).some(l=>l.to===active && l.label==='activate'))
  assert.ok(links.get(active).some(l=>l.from===idle))
})
