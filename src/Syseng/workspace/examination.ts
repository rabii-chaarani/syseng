export type Intake = {id:string,scope:string,intent:string[],examinationId?:string}
export type Examination = {
  sourceRevision:string,examinationIntake:Intake,outcome:string,citations:string[],gaps:string[]
}

export function checkExamination(status:Examination,pin:string,scope:string,id?:string){
  const ref=status.examinationIntake
  if(!pin||status.sourceRevision!==pin||!ref?.id||ref.scope!==scope||(id&&id!==ref.id)||!Array.isArray(ref.intent)){
    throw new Error('The returned selection changed. Reopen the enrolled project.')
  }
  return ref
}

export function examinationBrief(status:Examination){
  const ref=status.examinationIntake
  const selection=JSON.stringify({repository:{snapshotKey:status.sourceRevision},scope:ref.scope})
  const intent=ref.intent.length?'\nEngineer intent (separate from observed evidence)\n'+JSON.stringify(ref.intent):''
  if(ref.examinationId){
    return 'Use examination '+JSON.stringify(ref.examinationId)+' to draft the supported SysML model. Cite the source and tests and flag missing evidence. Call syseng_validate_drafts with this examinationId and the ordered draft strings.'+intent
  }
  return 'Call syseng_examine_codebase with '+selection+'. Report citations, tests and evidence gaps. Do not modify the repository.'+intent
}
