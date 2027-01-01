import test from 'node:test'
import assert from 'node:assert/strict'
import {modelFiles,importModel} from '../../src/Syseng/workspace/importModel.ts'

test('open a folder sends only SysML sources and preserves nested paths',async()=>{
  const sources=['model/a/system.sysml','model/b/system.sysml'].map((path,i)=>({
    name:'system.sysml',webkitRelativePath:path,text:async()=>'package P'+i+';'
  }))
  const extra={name:'notes.txt',text:()=>assert.fail('unrelated file read')}
  const chosen=modelFiles([...sources,extra],true)
  assert.equal(chosen.length,2)
  const data=await importModel(chosen,async(op,request)=>{
    assert.equal(op,'importModel')
    assert.deepEqual(request.files,[
      {path:'model/a/system.sysml',contents:'package P0;'},
      {path:'model/b/system.sysml',contents:'package P1;'}
    ])
    return ['resolved']
  })
  assert.deepEqual(data,['resolved'])
  assert.throws(()=>modelFiles([extra],true))
  assert.throws(()=>modelFiles([extra,...sources],false))
})

test('file selection supports single or multiple sources and keeps JSON local',async()=>{
  const json=new File(['[{"@id":"A"}]'],'a.json')
  const source=new File(['package A;'],'a.sysml')
  assert.deepEqual(await importModel(modelFiles([json],false),()=>assert.fail('sent local JSON')), [{'@id':'A'}])
  assert.deepEqual(await importModel(modelFiles([source],false),async(_,body)=>body.files),[{path:'a.sysml',contents:'package A;'}])
  assert.equal(modelFiles([source,new File(['package B;'],'b.sysml')],false).length,2)
  assert.throws(()=>modelFiles([source,json],false))
})
