import { useState, useCallback } from 'react';
import { useWebSocket } from './hooks/useWebSocket';
import { ChatLog } from './components/ChatLog';
import { NeuralGraph } from './components/NeuralGraph';
import { TaskPanel } from './components/TaskPanel';
import { NodeInfo } from './components/NodeInfo';
import { ChildConfigDialog } from './components/ChildConfigDialog';
import { GraphNode } from './types/events';

// Configuration - can be overridden via environment
const WS_URL = import.meta.env.VITE_WS_URL || 'ws://localhost:8080/ws';
const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export default function App() {
  const { messages, nodes, edges, connected, clearMessages } = useWebSocket(WS_URL);
  const [selectedNode, setSelectedNode] = useState<GraphNode | null>(null);

  const handleNodeClick = useCallback((node: GraphNode) => {
    setSelectedNode(node);
  }, []);

  const handleCloseNodeInfo = useCallback(() => {
    setSelectedNode(null);
  }, []);

  const handleConfigSave = useCallback((childId: string, model: string) => {
    console.log(`Updated ${childId} to use model: ${model}`);
    // The dialog closes itself after successful save
  }, []);

  return (
    <div style={styles.app}>
      <header style={styles.header}>
        <h1 style={styles.title}>Claude Consensus Dashboard</h1>
        <div style={styles.headerInfo}>
          <span style={styles.connectionStatus}>
            <span
              style={{
                ...styles.statusDot,
                backgroundColor: connected ? '#00ff88' : '#ff4444',
              }}
            />
            {connected ? 'WebSocket Connected' : 'WebSocket Disconnected'}
          </span>
        </div>
      </header>

      <main style={styles.main}>
        <div style={styles.leftPanel}>
          <TaskPanel apiUrl={API_URL} connected={connected} />
          <div style={styles.graphContainer}>
            <NeuralGraph
              nodes={nodes}
              edges={edges}
              onNodeClick={handleNodeClick}
              width={580}
              height={350}
            />
          </div>
        </div>

        <div style={styles.rightPanel}>
          <ChatLog messages={messages} onClear={clearMessages} />
        </div>
      </main>

      {selectedNode && selectedNode.type === 'brain' && (
        <NodeInfo node={selectedNode} onClose={handleCloseNodeInfo} />
      )}

      {selectedNode && selectedNode.type === 'child' && (
        <ChildConfigDialog
          node={selectedNode}
          onClose={handleCloseNodeInfo}
          onSave={handleConfigSave}
        />
      )}
    </div>
  );
}

const styles: Record<string, React.CSSProperties> = {
  app: {
    minHeight: '100vh',
    backgroundColor: '#0f0f1a',
    color: '#ffffff',
    fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif',
  },
  header: {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    padding: '16px 24px',
    backgroundColor: '#16213e',
    borderBottom: '1px solid #333355',
  },
  title: {
    margin: 0,
    fontSize: '20px',
    fontWeight: 600,
    background: 'linear-gradient(90deg, #4a90d9, #00ff88)',
    WebkitBackgroundClip: 'text',
    WebkitTextFillColor: 'transparent',
    backgroundClip: 'text',
  },
  headerInfo: {
    display: 'flex',
    alignItems: 'center',
    gap: '24px',
  },
  connectionStatus: {
    display: 'flex',
    alignItems: 'center',
    gap: '8px',
    fontSize: '13px',
    color: '#888899',
  },
  statusDot: {
    width: '10px',
    height: '10px',
    borderRadius: '50%',
    boxShadow: '0 0 8px currentColor',
  },
  main: {
    display: 'flex',
    padding: '24px',
    gap: '24px',
    height: 'calc(100vh - 72px)',
    boxSizing: 'border-box',
  },
  leftPanel: {
    display: 'flex',
    flexDirection: 'column',
    gap: '24px',
    width: '600px',
    flexShrink: 0,
  },
  graphContainer: {
    flex: 1,
    minHeight: 0,
  },
  rightPanel: {
    flex: 1,
    minWidth: 0,
  },
};
