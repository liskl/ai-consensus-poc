import { useState, useEffect } from 'react';
import { GraphNode, ModelInfo, RegisteredChild } from '../types/events';

interface ChildConfigDialogProps {
  node: GraphNode | null;
  onClose: () => void;
  onSave: (childId: string, model: string) => void;
}

export function ChildConfigDialog({ node, onClose, onSave }: ChildConfigDialogProps) {
  const [models, setModels] = useState<ModelInfo[]>([]);
  const [childInfo, setChildInfo] = useState<RegisteredChild | null>(null);
  const [selectedModel, setSelectedModel] = useState<string>('');
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!node || node.type !== 'child') return;

    const fetchData = async () => {
      setLoading(true);
      setError(null);

      try {
        // Fetch available models and child info in parallel
        const [modelsRes, childrenRes] = await Promise.all([
          fetch('/api/models'),
          fetch('/api/children'),
        ]);

        if (!modelsRes.ok || !childrenRes.ok) {
          throw new Error('Failed to fetch configuration data');
        }

        const modelsData = await modelsRes.json();
        const childrenData: RegisteredChild[] = await childrenRes.json();

        setModels(modelsData.models || []);

        // Find the current child
        const child = childrenData.find((c) => c.child_id === node.id);
        if (child) {
          setChildInfo(child);
          setSelectedModel(child.model || '');
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : 'Failed to load configuration');
      } finally {
        setLoading(false);
      }
    };

    fetchData();
  }, [node]);

  if (!node || node.type !== 'child') return null;

  const handleSave = async () => {
    if (!selectedModel) return;

    setSaving(true);
    setError(null);

    try {
      const response = await fetch(`/api/children/${encodeURIComponent(node.id)}/config`, {
        method: 'PUT',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ model: selectedModel }),
      });

      if (!response.ok) {
        throw new Error('Failed to update configuration');
      }

      onSave(node.id, selectedModel);
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save configuration');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div style={styles.overlay} onClick={onClose}>
      <div style={styles.panel} onClick={(e) => e.stopPropagation()}>
        <div style={styles.header}>
          <h3 style={styles.title}>{node.id.toUpperCase()}</h3>
          <button onClick={onClose} style={styles.closeButton}>
            ×
          </button>
        </div>
        <div style={styles.content}>
          {loading ? (
            <div style={styles.loading}>Loading...</div>
          ) : error ? (
            <div style={styles.error}>{error}</div>
          ) : (
            <>
              <div style={styles.section}>
                <div style={styles.sectionTitle}>CONFIGURATION</div>
              </div>

              <div style={styles.formGroup}>
                <label style={styles.label}>Model:</label>
                <select
                  style={styles.select}
                  value={selectedModel}
                  onChange={(e) => setSelectedModel(e.target.value)}
                  disabled={saving}
                >
                  {models.map((model) => (
                    <option key={model.id} value={model.id}>
                      {model.name}
                    </option>
                  ))}
                </select>
              </div>

              {selectedModel && (
                <div style={styles.modelDescription}>
                  {models.find((m) => m.id === selectedModel)?.description || ''}
                </div>
              )}

              {childInfo && (
                <div style={styles.infoSection}>
                  <div style={styles.infoRow}>
                    <span style={styles.infoLabel}>URL:</span>
                    <span style={styles.infoValue}>{childInfo.url}</span>
                  </div>
                  <div style={styles.infoRow}>
                    <span style={styles.infoLabel}>Last Seen:</span>
                    <span style={styles.infoValue}>
                      {new Date(childInfo.last_seen).toLocaleTimeString()}
                    </span>
                  </div>
                </div>
              )}
            </>
          )}
        </div>
        <div style={styles.footer}>
          <button style={styles.cancelButton} onClick={onClose} disabled={saving}>
            Cancel
          </button>
          <button
            style={styles.saveButton}
            onClick={handleSave}
            disabled={loading || saving || !selectedModel}
          >
            {saving ? 'Saving...' : 'Save'}
          </button>
        </div>
      </div>
    </div>
  );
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
    minWidth: '350px',
    maxWidth: '450px',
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
  loading: {
    color: '#888899',
    textAlign: 'center',
    padding: '20px',
  },
  error: {
    color: '#ff4444',
    textAlign: 'center',
    padding: '20px',
  },
  section: {
    marginBottom: '16px',
  },
  sectionTitle: {
    color: '#4a90d9',
    fontSize: '11px',
    fontWeight: 600,
    letterSpacing: '1px',
    marginBottom: '12px',
  },
  formGroup: {
    display: 'flex',
    alignItems: 'center',
    gap: '12px',
    marginBottom: '12px',
  },
  label: {
    color: '#888899',
    fontSize: '13px',
    minWidth: '60px',
  },
  select: {
    flex: 1,
    backgroundColor: '#0f0f1a',
    border: '1px solid #333355',
    borderRadius: '4px',
    color: '#ffffff',
    fontSize: '13px',
    padding: '8px 12px',
    fontFamily: '"Fira Code", monospace',
    cursor: 'pointer',
    outline: 'none',
  },
  modelDescription: {
    color: '#888899',
    fontSize: '12px',
    fontStyle: 'italic',
    marginBottom: '16px',
    paddingLeft: '72px',
  },
  infoSection: {
    marginTop: '16px',
    paddingTop: '16px',
    borderTop: '1px solid #333355',
  },
  infoRow: {
    display: 'flex',
    alignItems: 'center',
    gap: '12px',
    marginBottom: '8px',
  },
  infoLabel: {
    color: '#888899',
    fontSize: '12px',
    minWidth: '70px',
  },
  infoValue: {
    color: '#ffffff',
    fontSize: '12px',
    fontFamily: '"Fira Code", monospace',
    wordBreak: 'break-all',
  },
  footer: {
    display: 'flex',
    justifyContent: 'flex-end',
    gap: '12px',
    padding: '12px 16px',
    backgroundColor: '#16213e',
    borderTop: '1px solid #333355',
    borderRadius: '0 0 8px 8px',
  },
  cancelButton: {
    backgroundColor: 'transparent',
    border: '1px solid #333355',
    borderRadius: '4px',
    color: '#888899',
    fontSize: '13px',
    padding: '8px 16px',
    cursor: 'pointer',
  },
  saveButton: {
    backgroundColor: '#4a90d9',
    border: 'none',
    borderRadius: '4px',
    color: '#ffffff',
    fontSize: '13px',
    padding: '8px 16px',
    cursor: 'pointer',
    fontWeight: 500,
  },
};
