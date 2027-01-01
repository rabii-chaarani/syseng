import test from 'node:test'
import assert from 'node:assert/strict'
import {examinationBrief,checkExamination} from '../../src/Syseng/workspace/examination.ts'

test('MCP handoff preserves project snapshot and scope and separates intent from evidence',()=>{
 const intake={id:'intake',scope:'src/nested path',intent:['Send a signal','No retry']}
 const status={sourceRevision:'snap',examinationIntake:intake,outcome:'question',citations:[],gaps:[]}
 assert.equal(checkExamination(status,'snap',intake.scope,'intake'),intake)
 const text=examinationBrief(status)
 assert.match(text,/syseng_examine_codebase/)
 assert.ok(text.includes(JSON.stringify({repository:{snapshotKey:'snap'},scope:intake.scope})))
 assert.match(text,/Send a signal/)
 assert.doesNotMatch(text,/syseng_validate_drafts/)
 for(const other of [{...status,sourceRevision:'other'},{...status,examinationIntake:null},{...status,examinationIntake:{...intake,scope:'src'}},{...status,examinationIntake:{...intake,id:'x'}}]){
   assert.throws(()=>checkExamination(other,'snap',intake.scope,'intake'))
 }
 const linked={...status,examinationIntake:{...intake,examinationId:'exam-3'},outcome:'accepted',citations:['timer.go:2']}
 assert.match(examinationBrief(linked),/syseng_validate_drafts/)
 assert.match(examinationBrief(linked),/exam-3/)
 assert.doesNotMatch(examinationBrief(linked),/syseng_examine_codebase/)
})
