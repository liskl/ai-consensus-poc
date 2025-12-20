import { GraphNode } from '../types/events';

interface NodeInfoProps {
  node: GraphNode | null;
  onClose: () => void;
}

export function NodeInfo({ node, onClose }: NodeInfoProps) {
  if (!node) return null;

  return (
    <div style={styles.overlay} onClick={onClose}>
      <div style={styles.panel} onClick={(e) => e.stopPropagation()}>
        <div style={styles.header}>
          <h3 style={styles.title}>
            {node.type === 'brain' ? 'BRAIN' : node.id.toUpperCase()}
          </h3>
          <button onClick={onClose} style={styles.closeButton}>
            ×
          </button>
        </div>
        <div style={styles.content}>
          <div style={styles.row}>
            <span style={styles.label}>Type:</span>
            <span style={styles.value}>{node.type}</span>
          </div>
          <div style={styles.row}>
            <span style={styles.label}>Status:</span>
            <span
              style={{
                ...styles.value,
                color: getStatusColor(node.status),
              }}
            >
              {node.status.toUpperCase()}
            </span>
          </div>
          <div style={styles.row}>
            <span style={styles.label}>Activity:</span>
            <div style={styles.activityBar}>
              <div
                style={{
                  ...styles.activityFill,
                  width: `${node.activity * 100}%`,
                  backgroundColor: getActivityColor(node.activity),
                }}
              />
            </div>
            <span style={styles.activityValue}>
              {Math.round(node.activity * 100)}%
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}

function getStatusColor(status: string): string {
  switch (status) {
    case 'processing':
      return '#00ff88';
    case 'complete':
      return '#0088ff';
    case 'error':
      return '#ff4444';
    default:
      return '#888899';
  }
}

function getActivityColor(activity: number): string {
  if (activity > 0.7) return '#00ff88';
  if (activity > 0.4) return '#ffd700';
  return '#4a90d9';
}

const styles: Record<string, React.CSSProperties> = {
  overlay: {
    position: 'fixed',
    top: 0,
    left: 0,
    right: 0,
    bottom: 0,
    backgroundColor: 'rgba(0, 0, 0, 0.5)',
    display: 'flex',
    justifyContent: 'center',
    alignItems: 'center',
    zIndex: 1000,
  },
  panel: {
    backgroundColor: '#1a1a2e',
    borderRadius: '8px',
    border: '1px solid #333355',
    minWidth: '300px',
    maxWidth: '400px',
  },
  header: {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    padding: '12px 16px',
    backgroundColor: '#16213e',
    borderBottom: '1px solid #333355',
    borderRadius: '8px 8px 0 0',
  },
  title: {
    margin: 0,
    fontSize: '14px',
    fontWeight: 600,
    color: '#ffffff',
    textTransform: 'uppercase',
    letterSpacing: '1px',
  },
  closeButton: {
    background: 'none',
    border: 'none',
    color: '#888899',
    fontSize: '24px',
    cursor: 'pointer',
    padding: '0 4px',
    lineHeight: 1,
  },
  content: {
    padding: '16px',
  },
  row: {
    display: 'flex',
    alignItems: 'center',
    marginBottom: '12px',
    gap: '12px',
  },
  label: {
    color: '#888899',
    fontSize: '13px',
    minWidth: '70px',
  },
  value: {
    color: '#ffffff',
    fontSize: '13px',
    fontFamily: '"Fira Code", monospace',
  },
  activityBar: {
    flex: 1,
    height: '8px',
    backgroundColor: '#0f0f1a',
    borderRadius: '4px',
    overflow: 'hidden',
  },
  activityFill: {
    height: '100%',
    borderRadius: '4px',
    transition: 'width 0.3s, background-color 0.3s',
  },
  activityValue: {
    color: '#ffffff',
    fontSize: '12px',
    fontFamily: '"Fira Code", monospace',
    minWidth: '40px',
    textAlign: 'right',
  },
};
