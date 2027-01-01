import {createSignal, onCleanup, onMount} from 'solid-js'
import {stages} from './workspace'

export type Panel = 'settings'|'start'|'trace'|'step'|'search'|''

function createPanel() {
  const [panel,setPanel]=createSignal<Panel>('')
  let dialog: HTMLDialogElement
  let focus: HTMLElement|null = null
  let returnToStart=false
  function open(kind: Panel) {
    if (!dialog.open) focus=document.activeElement as HTMLElement
    returnToStart=panel()==='start' && kind==='settings'
    setPanel(kind)
    if(!dialog.open) dialog.showModal()
    const field=dialog.querySelector<HTMLElement>('input:not([type=checkbox]),textarea')
    const target=field ?? dialog.querySelector<HTMLElement>('button:not(:disabled)')
    target?.focus()
  }
  function close() {
    if(returnToStart) return open('start')
    dialog.close()
    setPanel('')
    focus?.focus()
  }
  return {panel,open,close,bind:(el:HTMLDialogElement)=>{dialog=el}}
}

export function createNavigation(view:()=>string) {
  const [selected,setSelected]=createSignal(0)
  const [collapsed,setCollapsed]=createSignal(false)
  const [list,setList]=createSignal(window.matchMedia('(max-width: 840px)').matches)
  const dialog=createPanel()
  function select(index:number) {
    setSelected(index)
    if(index>=0) queueMicrotask(()=>document.querySelector<HTMLElement>('.node.active,.stage-list button[aria-pressed=true]')?.scrollIntoView({block:'nearest',inline:'nearest'}))
  }
  const move=(delta:number)=>select((Math.max(selected(),0)+delta+stages.length)%stages.length)
  const key=(event:KeyboardEvent)=>{
    if (dialog.panel()) return
    if(view()!=='Stages'){
      if((event.metaKey||event.ctrlKey)&&event.key.toLowerCase()==='k'){
        event.preventDefault()
        document.querySelector<HTMLInputElement>('#element-search')?.focus()
      }
      return
    }
    if(event.key==='Escape') select(-1)
    if((event.metaKey||event.ctrlKey)&&event.key.toLowerCase()==='k'){
      event.preventDefault()
      dialog.open('search')
    }
    if(!['ArrowLeft','ArrowRight'].includes(event.key))return
    if((event.target as HTMLElement)?.closest('input,textarea,.seg'))return
    event.preventDefault()
    move(event.key==='ArrowLeft'?-1:1)
  }
  onMount(()=>window.addEventListener('keydown',key))
  onCleanup(()=>window.removeEventListener('keydown',key))
  return {...dialog,selected,select,move,list,setList,collapsed,setCollapsed}
}

export type Navigation = ReturnType<typeof createNavigation>
