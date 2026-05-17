import { useCallback, useEffect, useState } from 'react'
import ReactFlow, {
  Background,
  Controls,
  addEdge,
  applyNodeChanges,
  applyEdgeChanges,
} from 'reactflow'

import 'reactflow/dist/style.css'

import api from './api'

function App() {
  const [nodes, setNodes] = useState([])
  const [edges, setEdges] = useState([])
  const [treeName, setTreeName] = useState('New Tree')

  const onNodesChange = useCallback(
    (changes) => setNodes((nds) => applyNodeChanges(changes, nds)),
    []
  )

  const onEdgesChange = useCallback(
    (changes) => setEdges((eds) => applyEdgeChanges(changes, eds)),
    []
  )

  const onConnect = useCallback(
    (connection) => setEdges((eds) => addEdge(connection, eds)),
    []
  )

  const addNode = () => {
    const id = Date.now().toString()

    const newNode = {
      id,
      position: {
        x: Math.random() * 400,
        y: Math.random() * 400,
      },
      data: {
        label: 'New Skill',
      },
    }

    setNodes((prev) => [...prev, newNode])
  }

  const saveTree = async () => {
    const payload = {
      name: treeName,
      nodes: nodes.map((n) => ({
        title: n.data.label,
        x: n.position.x,
        y: n.position.y,
        imageUrl: '',
      })),
      connections: edges.map((e) => ({
        fromNode: parseInt(e.source),
        toNode: parseInt(e.target),
      })),
    }

    await api.post('/trees', payload)

    alert('Saved!')
  }

  const loadTrees = async () => {
    const res = await api.get('/trees')

    if (res.data.length === 0) return

    const tree = res.data[0]

    setTreeName(tree.name)

    setNodes(
      tree.nodes.map((n, index) => ({
        id: String(index + 1),
        position: {
          x: n.x,
          y: n.y,
        },
        data: {
          label: n.title,
        },
      }))
    )

    setEdges(
      tree.connections.map((c, index) => ({
        id: String(index),
        source: String(c.fromNode),
        target: String(c.toNode),
      }))
    )
  }

  useEffect(() => {
    loadTrees()
  }, [])

  return (
    <div className="app">
      <div className="toolbar">
        <input
          value={treeName}
          onChange={(e) => setTreeName(e.target.value)}
        />

        <button onClick={addNode}>Add Skill</button>
        <button onClick={saveTree}>Save</button>
      </div>

      <div className="editor">
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onConnect={onConnect}
          fitView
        >
          <Background />
          <Controls />
        </ReactFlow>
      </div>
    </div>
  )
}

export default App
