import { For, createSignal } from 'solid-js'
import Checkbox from '@suid/material/Checkbox'
import Button from '@suid/material/Button'
import { approvalPoints, changePoint, type Selection } from './approval'
import { behaviour, displayName, type Settings } from './workspace'

export default function ApprovalEditor(props: {
  busy: boolean, editable: boolean, current: Settings, save: (selection: Selection, expectedRevision: string) => Promise<void>, dismiss: () => void
}) {
  const opening = props.current
  const readOnly = !!opening.policyRevision && !props.editable
  const [draft, setDraft] = createSignal(opening.selection)
  const save=()=>props.save(draft(),opening.policyRevision)
  return <>
    <h2 id="panel-title">Approval points</h2>
    <p>{readOnly ? 'Current project settings. Reopen with engineer confirmation enabled to make changes.' : 'Choose when Syseng waits for you. Validation and simulation always run.'}</p>
    <SelectionFields points={opening.availablePoints} draft={draft()} edit={setDraft} disabled={props.busy||readOnly}/>
    {!opening.policyRevision && <p>Preview only. Connect to the broker to save settings.</p>}
    <div class="actions">
      <Button disabled={props.busy} onClick={props.dismiss}>{readOnly?'Done':'Cancel'}</Button>
      {props.editable && <Button variant="contained" disabled={props.busy||!opening.policyRevision} onClick={save}>{props.busy ? 'Waiting for engineer confirmation…' : 'Save changes'}</Button>}
    </div>
  </>
}

function SelectionFields(props:{points:string[],draft:Selection,edit:(next:Selection)=>void,disabled:boolean}) {
  const selected=()=>approvalPoints(props.points,props.draft)
  return <fieldset disabled={props.disabled}>
      <legend>Start from a preset</legend>
      <div class="seg presets">
        <button type="button" aria-pressed={props.draft.preset === 'human'} onClick={()=>props.edit({preset:'human',points:[]})}>Human approval</button>
        <button type="button" aria-pressed={props.draft.preset === 'autonomous'} onClick={()=>props.edit({preset:'autonomous',points:[]})}>Autonomous</button>
      </div>
      <div class="summary">
        <strong aria-live="polite">{selected().length ? selected().length + ' of ' + props.points.length + ' selected' : 'No human approvals'}</strong>
        <button type="button" class="link" onClick={()=>props.edit({preset:'custom',points:[]})}>Clear all</button>
      </div>
      <For each={props.points}>{point =>{
        const child=behaviour.find(stage=>stage.label===point)
        return <>
          {child===behaviour[0] && <h3 class="behaviour-title">5 · Behaviour</h3>}
          <label class="check" classList={{substep:!!child}}>
            <Checkbox checked={selected().includes(point)} onChange={()=>props.edit(changePoint(props.points,props.draft,point))} />
            {child && <span class="sr-only">Behaviour </span>}{child && child.id+' · '}{displayName(point)}
          </label>
        </>
      }}</For>
    </fieldset>
}
