import type {Model,Wire} from './model'

export type Point={id:string,x:number,y:number}
const children=(graph:Model,id:string)=>(graph.links.get(id)??[]).filter(l=>l.label==='contains'&&l.from===id).map(l=>l.to)
export function rootFor(graph:Model,behaviour:boolean){
  const candidates=[...graph.wires.entries()].filter(([id,edges])=>{
    const node=graph.nodes.get(id)
    return edges.length&&node?.kind===(behaviour?'ActionDefinition':'PartDefinition')
  })
  if(behaviour)return candidates.sort(([a],[b])=>a.localeCompare(b)).find(([id])=>graph.nodes.get(id)?.name.endsWith('Workflow')&&graph.nodes.get(id)?.path.includes('Workflow::'))?.[0]||candidates[0]?.[0]
  const nested=new Set<string>()
  for(const [id] of candidates)for(const part of children(graph,id)){
    for(const l of graph.links.get(part)??[])if(l.label==='typed by'&&l.from===part)nested.add(l.to)
  }
  return candidates.sort(([a,x],[b,y])=>Number(nested.has(a))-Number(nested.has(b))||y.length-x.length)[0]?.[0]
}

function rank(ids:string[],edges:Wire[]){
  // Ignore back edges only for ranking. The diagram still draws every loop.
  const outgoing=new Map(ids.map(id=>[id,[] as string[]]))
  const incoming=new Set(edges.map(e=>e.to))
  for(const e of edges)outgoing.get(e.from)?.push(e.to)
  const visiting=new Set<string>(),seen=new Set<string>(),order:string[]=[]
  function visit(id:string){
    if(seen.has(id))return
    seen.add(id)
    visiting.add(id)
    const forward=outgoing.get(id)!.filter(to=>!visiting.has(to))
    outgoing.set(id,forward)
    forward.forEach(visit)
    visiting.delete(id)
    order.push(id)
  }
  ids.filter(id=>!incoming.has(id)).forEach(visit)
  ids.forEach(visit)
  const levels=new Map(ids.map(id=>[id,0]))
  for(const id of order.reverse()){
    for(const to of outgoing.get(id)!)levels.set(to,Math.max(levels.get(to)!,levels.get(id)!+1))
  }
  return levels
}

function layout(ids:string[],edges:Wire[]){
  const levels=rank(ids,edges)
  const columns=new Map<number,string[]>()
  for(const id of ids){
    const level=levels.get(id)??0
    if(!columns.has(level))columns.set(level,[])
    columns.get(level)!.push(id)
  }
  const height=Math.max(1,...[...columns.values()].map(c=>c.length))*112+72
  const nodes:Point[]=[]
  for(const [level,column] of columns)column.forEach((id,i)=>{
    nodes.push({id,x:112+level*254,y:height/2+(i-(column.length-1)/2)*112})
  })
  nodes.sort((a,b)=>a.x-b.x||a.y-b.y)
  return {nodes,width:224+Math.max(0,columns.size-1)*254,height}
}

export function diagram(graph:Model,selected:string){
  const current=graph.nodes.get(selected)
  const parent=graph.links.get(selected)?.find(l=>l.to===selected&&l.label==='contains')?.from
  const scope=graph.wires.get(selected)?.length?selected:parent&&graph.wires.get(parent)?.length?parent:selected
  const behaviour=current?.view==='Behaviour'
  const wires=graph.wires.get(scope)||[]
  const ids=new Set<string>()
  for(const edge of wires){
    if(graph.nodes.has(edge.from))ids.add(edge.from)
    if(graph.nodes.has(edge.to))ids.add(edge.to)
  }
  for(const id of children(graph,scope)){
    const kind=graph.nodes.get(id)?.kind||''
    if(behaviour?/^(ActionUsage|StateUsage|DecisionNode|MergeNode|ForkNode|JoinNode)$/.test(kind):kind==='PartUsage'||kind==='PortUsage')ids.add(id)
  }
  if(!ids.size)for(const id of children(graph,scope))if(graph.nodes.get(id)?.view===current?.view)ids.add(id)
  if(!ids.size)ids.add(selected)
  const edges=wires.filter(e=>ids.has(e.from)&&ids.has(e.to))
  const machine=graph.nodes.get(scope)?.kind.includes('State')
  const title=behaviour?(machine?'State machine':'Action sequence'):'Architecture map'
  return {scope,edges,behaviour,title,...layout([...ids],edges)}
}

export function drillTargets(graph:Model,id:string){
  const bindings=children(graph,id).filter(child=>['PerformActionUsage','ExhibitStateUsage'].includes(graph.nodes.get(child)?.kind||''))
  const targets=new Set<string>()
  for(const source of [id,...bindings]){
    for(const link of graph.links.get(source)??[]){
      if(link.from!==source||link.label!=='typed by'||link.to===id)continue
      const target=graph.nodes.get(link.to)
      if(target&&(/^(Action|State|Part)Definition$/.test(target.kind)||graph.wires.get(target.id)?.length))targets.add(target.id)
    }
  }
  return [...targets].map(key=>graph.nodes.get(key)!)
}

export function diagramEntries(graph:Model,scene:ReturnType<typeof diagram>){
  const name=(id:string)=>{
    const node=graph.nodes.get(id)!
    return node.context?node.path:node.name
  }
  const nodes=scene.nodes.map(({id},i)=>({node:graph.nodes.get(id)!,label:(i+1)+' · '+name(id)}))
  const wires=scene.edges.map((wire,i)=>({wire,label:'Link '+(i+1)+' · '+name(wire.from)+' → '+name(wire.to)+' '+wire.label}))
  return [...nodes,...wires]
}
