import { useState, FormEvent } from 'react';
import { TaskResponse } from '../types/events';

interface TaskPanelProps {
  apiUrl: string;
  connected: boolean;
}

export function TaskPanel({ apiUrl, connected }: TaskPanelProps) {
  const [prompt, setPrompt] = useState('');
  const [loading, setLoading] = useState(false);
  const [currentTask, setCurrentTask] = useState<TaskResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!prompt.trim() || loading) return;

    setLoading(true);
    setError(null);
    setCurrentTask(null);

    try {
      const response = await fetch(`${apiUrl}/task`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ prompt: prompt.trim() }),
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      const data = await response.json();
      setCurrentTask(data);

      // Start polling for status
      pollTaskStatus(data.task_id);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to submit task');
      setLoading(false);
    }
  };

  const pollTaskStatus = async (taskId: string) => {
    const maxAttempts = 120; // 2 minutes max
    let attempts = 0;

    const poll = async () => {
      try {
        const response = await fetch(`${apiUrl}/task/${taskId}`);
        if (!response.ok) {
          throw new Error(`HTTP ${response.status}`);
        }

        const data: TaskResponse = await response.json();
        setCurrentTask(data);

        if (data.status === 'completed' || data.status === 'error') {
          setLoading(false);
          return;
        }

        attempts++;
        if (attempts < maxAttempts) {
          setTimeout(poll, 1000);
        } else {
          setLoading(false);
          setError('Task polling timeout');
        }
      } catch (err) {
        attempts++;
        if (attempts < maxAttempts) {
          setTimeout(poll, 2000); // Retry with longer delay on error
        } else {
          setLoading(false);
          setError('Failed to poll task status');
        }
      }
    };

    poll();
  };

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <h3 style={styles.title}>Submit Task</h3>
        <div style={styles.status}>
          <span
            style={{
              ...styles.statusDot,
              backgroundColor: connected ? '#00ff88' : '#ff4444',
            }}
          />
          {connected ? 'Connected' : 'Disconnected'}
        </div>
      </div>

      <form onSubmit={handleSubmit} style={styles.form}>
        <textarea
          value={prompt}
          onChange={(e) => setPrompt(e.target.value)}
          placeholder="Enter your task prompt..."
          style={styles.textarea}
          disabled={loading}
          rows={3}
        />
        <button
          type="submit"
          disabled={loading || !prompt.trim()}
          style={{
            ...styles.button,
            opacity: loading || !prompt.trim() ? 0.5 : 1,
            cursor: loading || !prompt.trim() ? 'not-allowed' : 'pointer',
          }}
        >
          {loading ? 'Processing...' : 'Submit Task'}
        </button>
      </form>

      {error && <div style={styles.error}>{error}</div>}

      {currentTask && (
        <div style={styles.taskInfo}>
          <div style={styles.taskRow}>
            <span style={styles.taskLabel}>Task ID:</span>
            <span style={styles.taskValue}>{currentTask.task_id}</span>
          </div>
          <div style={styles.taskRow}>
            <span style={styles.taskLabel}>Status:</span>
            <span
              style={{
                ...styles.taskValue,
                color: getStatusColor(currentTask.status),
              }}
            >
              {currentTask.status.toUpperCase()}
            </span>
          </div>
          {currentTask.iterations !== undefined && (
            <div style={styles.taskRow}>
              <span style={styles.taskLabel}>Iterations:</span>
              <span style={styles.taskValue}>{currentTask.iterations}</span>
            </div>
          )}
          {currentTask.result && (
            <div style={styles.resultContainer}>
              <span style={styles.taskLabel}>Result:</span>
              <pre style={styles.result}>{currentTask.result}</pre>
            </div>
          )}
          {currentTask.error && (
            <div style={styles.resultContainer}>
              <span style={styles.taskLabel}>Error:</span>
              <pre style={styles.errorResult}>{currentTask.error}</pre>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

function getStatusColor(status: string): string {
  switch (status) {
    case 'completed':
      return '#00ff88';
    case 'error':
      return '#ff4444';
    case 'processing':
      return '#ffd700';
    default:
      return '#888899';
  }
}

const styles: Record<string, React.CSSProperties> = {
  container: {
    display: 'flex',
    flexDirection: 'column',
    backgroundColor: '#1a1a2e',
    borderRadius: '8px',
    overflow: 'hidden',
    border: '1px solid #333355',
  },
  header: {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    padding: '12px 16px',
    backgroundColor: '#16213e',
    borderBottom: '1px solid #333355',
  },
  title: {
    margin: 0,
    fontSize: '14px',
    fontWeight: 600,
    color: '#ffffff',
    textTransform: 'uppercase',
    letterSpacing: '1px',
  },
  status: {
    display: 'flex',
    alignItems: 'center',
    gap: '6px',
    fontSize: '12px',
    color: '#888899',
  },
  statusDot: {
    width: '8px',
    height: '8px',
    borderRadius: '50%',
  },
  form: {
    padding: '16px',
    display: 'flex',
    flexDirection: 'column',
    gap: '12px',
  },
  textarea: {
    width: '100%',
    padding: '12px',
    backgroundColor: '#0f0f1a',
    border: '1px solid #333355',
    borderRadius: '4px',
    color: '#ffffff',
    fontSize: '14px',
    fontFamily: 'inherit',
    resize: 'vertical',
    boxSizing: 'border-box',
  },
  button: {
    padding: '12px 24px',
    backgroundColor: '#4a90d9',
    border: 'none',
    borderRadius: '4px',
    color: '#ffffff',
    fontSize: '14px',
    fontWeight: 600,
    transition: 'background-color 0.2s',
  },
  error: {
    margin: '0 16px 16px',
    padding: '12px',
    backgroundColor: 'rgba(255, 68, 68, 0.1)',
    border: '1px solid #ff4444',
    borderRadius: '4px',
    color: '#ff4444',
    fontSize: '13px',
  },
  taskInfo: {
    padding: '16px',
    borderTop: '1px solid #333355',
  },
  taskRow: {
    display: 'flex',
    justifyContent: 'space-between',
    marginBottom: '8px',
    fontSize: '13px',
  },
  taskLabel: {
    color: '#888899',
  },
  taskValue: {
    color: '#ffffff',
    fontFamily: '"Fira Code", monospace',
  },
  resultContainer: {
    marginTop: '12px',
  },
  result: {
    marginTop: '8px',
    padding: '12px',
    backgroundColor: '#0f0f1a',
    border: '1px solid #333355',
    borderRadius: '4px',
    color: '#00ff88',
    fontSize: '12px',
    fontFamily: '"Fira Code", monospace',
    whiteSpace: 'pre-wrap',
    wordBreak: 'break-word',
    maxHeight: '200px',
    overflowY: 'auto',
  },
  errorResult: {
    marginTop: '8px',
    padding: '12px',
    backgroundColor: 'rgba(255, 68, 68, 0.1)',
    border: '1px solid #ff4444',
    borderRadius: '4px',
    color: '#ff4444',
    fontSize: '12px',
    fontFamily: '"Fira Code", monospace',
    whiteSpace: 'pre-wrap',
    wordBreak: 'break-word',
  },
};
