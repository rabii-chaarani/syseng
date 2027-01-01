import { For, createSignal } from 'solid-js'
import Checkbox from '@suid/material/Checkbox'
import Button from '@suid/material/Button'
import { approvalPoints, changePoint, type Selection } from './approval'
import { behaviour, displayName, type Settings } from './workspace'

export default function ApprovalEditor(props: {
  editable: boolean, current: Settings, save: (selection: Selection, expectedRevision: string) => Promise<void>, dismiss: () => void
}) {
  const opening = props.current
  const readOnly = !!opening.policyRevision && !props.editable
  const [draft, setDraft] = createSignal(opening.selection)
  const [saving, setSaving] = createSignal(false)
  const [error, setError] = createSignal('')
  const points = () => opening.availablePoints
  const selected = () => approvalPoints(points(), draft())
  const edit = (value: Selection) => { setError(''); setDraft(value) }
  async function save() {
    setSaving(true)
    try { await props.save(draft(), opening.policyRevision) }
    catch (e) { setError((e as Error).message) }
    finally { setSaving(false) }
  }
  return <>
    <h2 id="panel-title">Approval points</h2>
    <p>{readOnly ? 'Current project settings. Only an enrolled engineer can change approval points.' : 'Choose when Syseng waits for you. Validation and simulation always run.'}</p>
    <fieldset disabled={saving()||readOnly}>
      <legend>Start from a preset</legend>
      <div class="seg presets">
        <button type="button" aria-pressed={draft().preset === 'human'} onClick={()=>edit({preset:'human',points:[]})}>Human approval</button>
        <button type="button" aria-pressed={draft().preset === 'autonomous'} onClick={()=>edit({preset:'autonomous',points:[]})}>Autonomous</button>
      </div>
      <div class="summary">
        <strong aria-live="polite">{selected().length ? selected().length + ' of ' + points().length + ' selected' : 'No human approvals'}</strong>
        <button type="button" class="link" onClick={()=>edit({preset:'custom',points:[]})}>Clear all</button>
      </div>
      <For each={points()}>{point =>{
        const child=behaviour.find(stage=>stage.label===point)
        return <>
          {child===behaviour[0] && <h3 class="behaviour-title">5 · Behaviour</h3>}
          <label class="check" classList={{substep:!!child}}>
            <Checkbox checked={selected().includes(point)} onChange={()=>edit(changePoint(points(),draft(),point))} />
            {child && <span class="sr-only">Behaviour </span>}{child && child.id+' · '}{displayName(point)}
          </label>
        </>
      }}</For>
    </fieldset>
    {!opening.policyRevision && <p>Preview only. Connect to the broker to save settings.</p>}
    <div role="alert">{error()}</div>
    <div class="actions">
      <Button disabled={saving()} onClick={props.dismiss}>{readOnly?'Done':'Cancel'}</Button>
      {props.editable && <Button variant="contained" disabled={saving()||!opening.policyRevision} onClick={save}>{saving() ? 'Saving…' : 'Save changes'}</Button>}
    </div>
  </>
}
