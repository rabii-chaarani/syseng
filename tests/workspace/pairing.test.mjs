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
