type ElementRow = Record<string,unknown> & {'@id':string,'@type':string}
export type View = 'Architecture'|'Behaviour'|'Related'
export type ModelNode = {id:string,kind:string,name:string,path:string,view:View,source:string,context?:string}
export type Link = {from:string,to:string,label:string}
export type Wire = Link & {id:string}
export type Model = {nodes:Map<string,ModelNode>,links:Map<string,Link[]>,wires:Map<string,Wire[]>}

function viewOf(kind:string):View{
  if(/Part|Port|Interface|Connection|Allocation|Item|Connector|Block/.test(kind))return 'Architecture'
  if(/Action|State|Transition|Succession|Flow|ControlNode|Event|Decision|Fork|Join|Merge/.test(kind))return 'Behaviour'
  return 'Related'
}
const ref=(id:string)=>({'@id':id})
function references(value:unknown):string[]{
  if(Array.isArray(value))return value.flatMap(references)
  if(value && typeof value==='object' && '@id' in value && typeof value['@id']==='string')return [value['@id']]
  return []
}
function readElements(input:unknown){
  if(!Array.isArray(input)||!input.length)throw new Error('Choose a SysML API JSON export containing model elements.')
  const rows=new Map<string,ElementRow>()
  for(const row of input){
    const id=row?.['@id'],kind=row?.['@type']
    if(typeof id!=='string'||!id||typeof kind!=='string'||!kind||rows.has(id))throw new Error('Every element needs a unique ID and a type.')
    rows.set(id,row)
  }
  return rows
}
function nodeFor(row:ElementRow):ModelNode|undefined{
  const id=row['@id'],kind=row['@type']
  if(!row.declaredName&&!row.qualifiedName&&row.isEnd)return
  const name=row.declaredName||row.declaredShortName||(row.qualifiedName&&row.name)
  const source=String(row['sysx:sourceText']||'').trim()
  if(!name && !(source && /TransitionUsage|ConnectionUsage|InterfaceUsage|ActionUsage|StateUsage/.test(kind)))return
  const path=String(row.qualifiedName||row['sysx:positionalName']||id)
  return {id,kind,name:String(name||source.split('\n')[0]),path,view:viewOf(kind),source}
}

// OpenSysML 0.13 omits standard-library elements unless exported with stubs.
const boundaries=new Map([
  ['9a0d2905-0f9c-5bb4-af74-9780d6db1817','start'],
  ['0cdc3cd3-b06c-5c32-beda-0cf4ba164a64','done']
])
function addBoundary(id:string,nodes:Model['nodes'],links:Model['links']){
  const name=boundaries.get(id)
  if(name&&!nodes.has(id)){
    nodes.set(id,{id,name,kind:'ActionUsage',view:'Behaviour',path:'Actions::Action::'+name,source:''})
    links.set(id,[])
  }
}

function showContexts(nodes:Model['nodes']){
  const names=new Set<string>(),duplicates=new Set<string>()
  for(const n of nodes.values()){
    if(names.has(n.name))duplicates.add(n.name)
    names.add(n.name)
  }
  for(const n of nodes.values()){
    if(duplicates.has(n.name))n.context=n.path.split('::').slice(0,-1).join('::')||n.id
  }
}

export function indexModel(input:unknown):Model{
  const rows=readElements(input)
  const nodes=new Map<string,ModelNode>(),links=new Map<string,Link[]>()
  for(const row of rows.values()){
    const node=nodeFor(row)
    if(node){nodes.set(node.id,node);links.set(node.id,[])}
  }
  if(!nodes.size)throw new Error('No named model elements found in this export.')
  const wires=new Map<string,Wire[]>()
  const chains=new Map<string,string[]>()
  for(const row of rows.values()){
    if(row['@type']!=='FeatureChaining')continue
    const [id]=references(row.source)
    if(!chains.has(id))chains.set(id,[])
    chains.get(id)!.push(...references(row.target))
  }
  const seen=new Set<string>()
  function connect(a:unknown,b:unknown,label:string){
    for(const from of references(a))for(const to of references(b)){
      addBoundary(from,nodes,links)
      addBoundary(to,nodes,links)
      if(from===to||(!nodes.has(from)&&!nodes.has(to)))continue
      if((rows.has(from)&&!nodes.has(from))||(rows.has(to)&&!nodes.has(to)))continue
      const key=JSON.stringify([from,to,label])
      if(seen.has(key))continue
      seen.add(key)
      const link={from,to,label}
      links.get(from)?.push(link)
      links.get(to)?.push(link)
    }
  }
  for(const row of rows.values()){
    const kind=row['@type']
    if(/^(ConnectionUsage|InterfaceUsage|SuccessionAsUsage|Succession|TransitionUsage)$/.test(kind)){
      const owner=references(row.owner)[0]
      const parent=rows.get(owner)
      const scope=parent?.['@type']==='TransitionUsage'?references(parent.owner)[0]:owner
      if(scope){
        const list=wires.get(scope)??[]
        for(const a of references(row.source))for(const b of references(row.target)){
          const left=chains.get(a)??[a],right=chains.get(b)??[b]
          const from=left[0],to=right[0],id=row['@id']
          if(kind==='SuccessionAsUsage'&&parent?.['@type']==='TransitionUsage'&&parent.source&&parent.target)continue
          const ports=[left,right].map(path=>nodes.get(path.at(-1)!)?.name||'')
          const label=left.length>1||right.length>1?ports.join(' → '):String(row.declaredName||'')
          list.push({from,to,id,label})
          if(chains.has(a)||chains.has(b)){
            connect(ref(from),ref(to),String(row.declaredName||'connected to'))
            for(const port of [...left,...right])connect(row,ref(port),'endpoint')
          }
        }
        wires.set(scope,list)
      }
    }
    if(kind==='RequirementVerificationMembership'){
      for(const id of references(row.owner)){
        const owner=rows.get(id)
        const verifier=owner?.['@type'].startsWith('VerificationCase')?owner:owner?.owner
        for(const target of references(row.target))connect(verifier,rows.get(target)?.references||row.target,'verifies')
      }
    }
    if(kind==='Dependency')connect(row.client,row.supplier,'depends on')
    if(kind==='SatisfyRequirementUsage')connect(row.subject,row.references,'satisfies')
    if(row.source && row.target && !/Membership|FeatureTyping|Subsetting/.test(kind)){
      connect(row.source,row.target,String(row.declaredName||kind).replace(/AsUsage|Usage/g,'').replace(/([a-z])([A-Z])/g,'$1 $2').toLowerCase())
    }
    if(!nodes.has(row['@id']))continue
    connect(row.owner,row,'contains')
    connect(row,row.type,'typed by')
    connect(row,row.references,'references')
    connect(row,row.subject,'subject')
    connect(row,row.verifiedRequirement,'verifies')
    if(/Connection|Interface|Transition|Succession/.test(kind)){
      connect(row.source,row,'source of')
      connect(row,row.target,'targets')
    }
  }
  showContexts(nodes)
  return {nodes,links,wires}
}
