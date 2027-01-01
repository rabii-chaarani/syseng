import {createSignal} from 'solid-js'
import {rootFor} from './diagram'
import type {Model,View} from './model'

export function modelSelection(){
  const [view,setView]=createSignal<View|'Stages'>('Architecture')
  const [model,setModel]=createSignal<Model>()
  const [element,setElement]=createSignal('')
  const [fileName,setFileName]=createSignal('')
  const last=new Map<View,string>()
  const [history,setHistory]=createSignal<string[]>([])
  const previous=()=>model()?.nodes.get(history().at(-1)??'')
  function select(id:string,remember=true){
    const current=element()
    if(remember&&current&&id!==current)setHistory(path=>[...path,current])
    setElement(id)
  }
  function back(){
    const node=previous()
    if(!node)return
    setHistory(path=>path.slice(0,-1))
    follow(node.id,false)
  }
  function choose(next:View|'Stages'){
    setView(next)
    const graph=model()
    if(next==='Stages'||!graph)return
    const entries=[...graph.nodes.values()].filter(n=>n.view===next)
    const preferred=next==='Related'?undefined:rootFor(graph,next==='Behaviour')
    const root=entries.find(n=>graph.links.get(n.id)?.some(l=>l.from===n.id&&l.label==='contains'))
    select(last.get(next)||preferred||root?.id||entries[0]?.id||'')
  }
  function follow(id:string,remember=true){
    const node=model()?.nodes.get(id)
    if(node){last.set(node.view,id);setView(node.view);select(id,remember)}
  }
  function closeModel(){last.clear();setHistory([]);setModel(undefined);setElement('');setFileName('')}
  function show(graph:Model,name:string,previous?:string){
    last.clear()
    setHistory([])
    setElement('')
    setModel(graph)
    setFileName(name)
    if(previous!==undefined&&view()==='Stages')return
    if(previous&&graph.nodes.has(previous))return follow(previous)
    const views=new Set([...graph.nodes.values()].map(n=>n.view))
    choose(views.has('Architecture')?'Architecture':views.has('Behaviour')?'Behaviour':'Related')
  }
  return {view,model,element,previous,back,fileName,setFileName,choose,follow,show,closeModel}
}
