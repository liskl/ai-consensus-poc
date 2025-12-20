import { useEffect, useRef } from 'react';
import { ChatMessage } from '../types/events';

interface ChatLogProps {
  messages: ChatMessage[];
  onClear?: () => void;
}

function formatTime(timestamp: string): string {
  const date = new Date(timestamp);
  return date.toLocaleTimeString('en-US', {
    hour12: false,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });
}

function getSenderColor(sender: string): string {
  if (sender === 'brain' || sender === 'BRAIN') return '#ffd700';
  if (sender === 'SYSTEM') return '#888888';
  if (sender.startsWith('child')) return '#00ff88';
  return '#ffffff';
}

function getMessageTypeStyle(type: ChatMessage['type']): React.CSSProperties {
  switch (type) {
    case 'system':
      return { fontStyle: 'italic', opacity: 0.8 };
    case 'error':
      return { color: '#ff4444' };
    default:
      return {};
  }
}

export function ChatLog({ messages, onClear }: ChatLogProps) {
  const containerRef = useRef<HTMLDivElement>(null);

  // Auto-scroll to bottom when new messages arrive
  useEffect(() => {
    if (containerRef.current) {
      containerRef.current.scrollTop = containerRef.current.scrollHeight;
    }
  }, [messages]);

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <h3 style={styles.title}>Communication Log</h3>
        {onClear && (
          <button onClick={onClear} style={styles.clearButton}>
            Clear
          </button>
        )}
      </div>
      <div ref={containerRef} style={styles.messageList}>
        {messages.length === 0 ? (
          <div style={styles.emptyState}>
            No messages yet. Submit a task to see communication.
          </div>
        ) : (
          messages.map((msg) => (
            <div key={msg.id} style={{ ...styles.message, ...getMessageTypeStyle(msg.type) }}>
              <span style={styles.timestamp}>[{formatTime(msg.timestamp)}]</span>
              <span style={{ ...styles.sender, color: getSenderColor(msg.from) }}>
                {msg.from.toUpperCase()}
              </span>
              <span style={styles.arrow}>→</span>
              <span style={{ ...styles.recipient, color: getSenderColor(msg.to) }}>
                {msg.to.toUpperCase()}
              </span>
              <span style={styles.colon}>:</span>
              <span style={styles.content}>{msg.content}</span>
            </div>
          ))
        )}
      </div>
    </div>
  );
}

const styles: Record<string, React.CSSProperties> = {
  container: {
    display: 'flex',
    flexDirection: 'column',
    height: '100%',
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
  clearButton: {
    padding: '4px 12px',
    fontSize: '12px',
    backgroundColor: 'transparent',
    border: '1px solid #555577',
    borderRadius: '4px',
    color: '#888899',
    cursor: 'pointer',
  },
  messageList: {
    flex: 1,
    overflowY: 'auto',
    padding: '8px 0',
    fontFamily: '"Fira Code", "Consolas", monospace',
    fontSize: '12px',
    lineHeight: '1.6',
  },
  emptyState: {
    padding: '20px',
    textAlign: 'center',
    color: '#666688',
    fontStyle: 'italic',
  },
  message: {
    padding: '6px 16px',
    whiteSpace: 'pre-wrap',
    wordBreak: 'break-word',
  },
  timestamp: {
    color: '#666688',
    marginRight: '8px',
  },
  sender: {
    fontWeight: 600,
    marginRight: '4px',
  },
  arrow: {
    color: '#444466',
    margin: '0 4px',
  },
  recipient: {
    fontWeight: 600,
    marginRight: '4px',
  },
  colon: {
    color: '#444466',
    marginRight: '8px',
  },
  content: {
    color: '#ccccdd',
  },
};
