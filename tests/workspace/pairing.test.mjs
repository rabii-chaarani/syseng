import assert from 'node:assert/strict'
import test from 'node:test'
import { openProject, call } from '../../src/Syseng/workspace/workspace.ts'

test('exchange launch link once before loading settings and clear transient information',async t=>{
  const sequence=[]
  const location={hash:'#launch',pathname:'/'}
  const history={replaceState(...args){sequence.push(args); location.hash=''}}
  t.mock.method(globalThis,'fetch',async (path, request)=>{
    assert.equal(location.hash,'')
    sequence.push([path, request.headers.Authorization])
    return Response.json(path==='/api/pair'?{session:'paired'}:{settings:{policyRevision:'first'},canEdit:false})
  })
  await openProject(location,history)
  await openProject(location,history)
  const result=await call('readApprovalPoints',{})
  assert.equal(result.settings.policyRevision,'first')
  assert.deepEqual(sequence,[[null,'','/'],['/api/pair','Bearer launch'],['/api/readApprovalPoints','Bearer paired']])
})

test('read only the requested design and a matching revision',async t=>{
  const {readWorkspace}=await import('../../src/Syseng/workspace/workspace.ts')
  const revision={stageName:'Needs',revisionKey:'r1',fingerprint:'f1'}
  const next={designId:'selected',stageName:'Needs',revision,modelApiJson:'[{}]'}
  t.mock.method(globalThis,'fetch',async (path,request)=>{
    assert.equal(path,'/api/readWorkspace')
    assert.deepEqual(JSON.parse(request.body),{designId:'selected'})
    return Response.json(next)
  })
  const result=await readWorkspace('selected')
  assert.deepEqual(result.status.revision,revision)
  assert.equal(result.modelApiJson,'[{}]')
  delete next.modelApiJson
  assert.equal((await readWorkspace('selected')).modelApiJson,undefined)
  next.designId='foreign'
  await assert.rejects(readWorkspace('selected'))
  next.designId='selected'
  next.revision.stageName='Use cases'
  await assert.rejects(readWorkspace('selected'))
  delete next.revision
  await assert.rejects(readWorkspace('selected'))
})
