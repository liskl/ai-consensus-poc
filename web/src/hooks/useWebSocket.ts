import { useEffect, useState, useCallback, useRef } from 'react';
import {
  Event,
  ChatMessage,
  GraphNode,
  GraphEdge,
  MessageData,
  NodeUpdateData,
  EdgeUpdateData,
  TaskData,
  IterationData,
  ErrorData,
  ChildRemovedData,
} from '../types/events';

// Initial graph state - just the brain, children register dynamically
const createInitialNodes = (): GraphNode[] => [
  { id: 'brain', type: 'brain', activity: 0.5, status: 'idle' },
];

const createInitialEdges = (): GraphEdge[] => [];

interface UseWebSocketReturn {
  messages: ChatMessage[];
  nodes: GraphNode[];
  edges: GraphEdge[];
  connected: boolean;
  reconnecting: boolean;
  connect: () => void;
  disconnect: () => void;
  clearMessages: () => void;
}

// Reconnection settings
const INITIAL_RECONNECT_DELAY = 1000; // 1 second
const MAX_RECONNECT_DELAY = 30000; // 30 seconds
const RECONNECT_BACKOFF_MULTIPLIER = 1.5;

export function useWebSocket(url: string): UseWebSocketReturn {
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [nodes, setNodes] = useState<GraphNode[]>(createInitialNodes);
  const [edges, setEdges] = useState<GraphEdge[]>(createInitialEdges);
  const [connected, setConnected] = useState(false);
  const [reconnecting, setReconnecting] = useState(false);
  const wsRef = useRef<WebSocket | null>(null);
  const messageIdRef = useRef(0);
  const reconnectTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const reconnectDelayRef = useRef(INITIAL_RECONNECT_DELAY);
  const manualDisconnectRef = useRef(false);

  const handleEvent = useCallback((event: Event) => {
    switch (event.type) {
      case 'message': {
        const data = event.data as MessageData;
        const newMessage: ChatMessage = {
          id: `msg-${messageIdRef.current++}`,
          timestamp: event.timestamp,
          from: data.from,
          to: data.to,
          content: data.content,
          type: 'message',
        };
        console.log('Adding chat message:', newMessage);
        setMessages((prev) => {
          console.log('Previous messages count:', prev.length);
          return [...prev.slice(-999), newMessage];
        });

        // Update edge when message is sent
        setEdges((prev) =>
          prev.map((e) => {
            const sourceId = typeof e.source === 'string' ? e.source : e.source.id;
            const targetId = typeof e.target === 'string' ? e.target : e.target.id;
            if (
              (sourceId === data.from && targetId === data.to) ||
              (sourceId === data.to && targetId === data.from)
            ) {
              return {
                ...e,
                strength: Math.min(1, e.strength + 0.1),
                messageCount: e.messageCount + 1,
              };
            }
            return e;
          })
        );
        break;
      }

      case 'node_update': {
        const data = event.data as NodeUpdateData;
        setNodes((prev) => {
          const existingNode = prev.find((n) => n.id === data.node_id);
          if (existingNode) {
            // Update existing node
            return prev.map((n) =>
              n.id === data.node_id
                ? { ...n, activity: data.activity, status: data.status }
                : { ...n, activity: Math.max(0.1, n.activity * 0.95) }
            );
          } else {
            // Add new node (child registered dynamically)
            console.log('Adding new node:', data.node_id, data.node_type);
            const newNode: GraphNode = {
              id: data.node_id,
              type: data.node_type || 'child',
              activity: data.activity,
              status: data.status,
            };
            return [...prev, newNode];
          }
        });

        // Also add edge to brain if this is a new child node
        if (data.node_type === 'child') {
          setEdges((prev) => {
            const edgeExists = prev.some((e) => {
              const sourceId = typeof e.source === 'string' ? e.source : e.source.id;
              const targetId = typeof e.target === 'string' ? e.target : e.target.id;
              return (
                (sourceId === 'brain' && targetId === data.node_id) ||
                (sourceId === data.node_id && targetId === 'brain')
              );
            });
            if (!edgeExists) {
              console.log('Adding new edge: brain ->', data.node_id);
              return [
                ...prev,
                { source: 'brain', target: data.node_id, strength: 0.1, messageCount: 0 },
              ];
            }
            return prev;
          });
        }
        break;
      }

      case 'child_removed': {
        const data = event.data as ChildRemovedData;
        console.log('Removing child:', data.child_id);

        // Remove the node
        setNodes((prev) => prev.filter((n) => n.id !== data.child_id));

        // Remove the edge
        setEdges((prev) =>
          prev.filter((e) => {
            const sourceId = typeof e.source === 'string' ? e.source : e.source.id;
            const targetId = typeof e.target === 'string' ? e.target : e.target.id;
            return sourceId !== data.child_id && targetId !== data.child_id;
          })
        );

        // Add system message
        const systemMessage: ChatMessage = {
          id: `msg-${messageIdRef.current++}`,
          timestamp: event.timestamp,
          from: 'SYSTEM',
          to: 'ALL',
          content: `Child ${data.child_id} disconnected (${data.reason || 'heartbeat timeout'})`,
          type: 'system',
        };
        setMessages((prev) => [...prev.slice(-999), systemMessage]);
        break;
      }

      case 'edge_update': {
        const data = event.data as EdgeUpdateData;
        setEdges((prev) =>
          prev.map((e) => {
            const sourceId = typeof e.source === 'string' ? e.source : e.source.id;
            const targetId = typeof e.target === 'string' ? e.target : e.target.id;
            if (sourceId === data.from && targetId === data.to) {
              return {
                ...e,
                strength: data.strength,
                messageCount: data.message_count,
              };
            }
            return e;
          })
        );
        break;
      }

      case 'task_start': {
        const data = event.data as TaskData;
        const systemMessage: ChatMessage = {
          id: `msg-${messageIdRef.current++}`,
          timestamp: event.timestamp,
          from: 'SYSTEM',
          to: 'ALL',
          content: `Task started: ${data.task_id}${data.prompt ? ` - "${data.prompt.slice(0, 50)}..."` : ''}`,
          type: 'system',
        };
        setMessages((prev) => [...prev.slice(-999), systemMessage]);

        // Activate brain
        setNodes((prev) =>
          prev.map((n) =>
            n.id === 'brain' ? { ...n, activity: 1.0, status: 'processing' } : n
          )
        );
        break;
      }

      case 'task_end': {
        const data = event.data as TaskData;
        const systemMessage: ChatMessage = {
          id: `msg-${messageIdRef.current++}`,
          timestamp: event.timestamp,
          from: 'SYSTEM',
          to: 'ALL',
          content: `Task completed: ${data.task_id}${data.result ? ` - Result: "${data.result.slice(0, 100)}..."` : ''}`,
          type: 'system',
        };
        setMessages((prev) => [...prev.slice(-999), systemMessage]);

        // Reset all nodes to idle
        setNodes((prev) =>
          prev.map((n) => ({ ...n, activity: 0.3, status: 'complete' }))
        );
        break;
      }

      case 'iteration': {
        const data = event.data as IterationData;
        const systemMessage: ChatMessage = {
          id: `msg-${messageIdRef.current++}`,
          timestamp: event.timestamp,
          from: 'SYSTEM',
          to: 'ALL',
          content: `Iteration ${data.iteration}: ${data.status}`,
          type: 'system',
        };
        setMessages((prev) => [...prev.slice(-999), systemMessage]);
        break;
      }

      case 'error': {
        const data = event.data as ErrorData;
        const errorMessage: ChatMessage = {
          id: `msg-${messageIdRef.current++}`,
          timestamp: event.timestamp,
          from: 'SYSTEM',
          to: 'ALL',
          content: `Error: ${data.error}`,
          type: 'error',
        };
        setMessages((prev) => [...prev.slice(-999), errorMessage]);

        // Mark relevant node as error
        if (data.task_id) {
          setNodes((prev) =>
            prev.map((n) =>
              n.id === 'brain' ? { ...n, status: 'error' } : n
            )
          );
        }
        break;
      }
    }
  }, []);

  const fetchAndSyncChildren = useCallback(async () => {
    try {
      const response = await fetch('/api/children');
      if (response.ok) {
        const children = await response.json();
        console.log('Fetched registered children:', children);

        // Reset to initial state (brain only) then add children
        // This handles the case where brain restarted with different children
        setNodes(() => {
          const brainNode: GraphNode = { id: 'brain', type: 'brain', activity: 0.5, status: 'idle' };
          const childNodes = children.map((child: { child_id: string }) => ({
            id: child.child_id,
            type: 'child' as const,
            activity: 0.3,
            status: 'idle' as const,
          }));
          return [brainNode, ...childNodes];
        });

        setEdges(() => {
          return children.map((child: { child_id: string }) => ({
            source: 'brain',
            target: child.child_id,
            strength: 0.1,
            messageCount: 0,
          }));
        });
      }
    } catch (err) {
      console.error('Failed to fetch children:', err);
    }
  }, []);

  const scheduleReconnect = useCallback(() => {
    if (manualDisconnectRef.current) {
      return;
    }

    setReconnecting(true);
    const delay = reconnectDelayRef.current;

    console.log(`Scheduling reconnect in ${delay}ms`);

    const reconnectMessage: ChatMessage = {
      id: `msg-${messageIdRef.current++}`,
      timestamp: new Date().toISOString(),
      from: 'SYSTEM',
      to: 'CLIENT',
      content: `Reconnecting in ${Math.round(delay / 1000)}s...`,
      type: 'system',
    };
    setMessages((prev) => [...prev.slice(-999), reconnectMessage]);

    reconnectTimeoutRef.current = setTimeout(() => {
      // Increase delay for next attempt (exponential backoff)
      reconnectDelayRef.current = Math.min(
        reconnectDelayRef.current * RECONNECT_BACKOFF_MULTIPLIER,
        MAX_RECONNECT_DELAY
      );
      connect();
    }, delay);
  }, []);

  const connect = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      return;
    }

    // Clear any pending reconnect
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
      reconnectTimeoutRef.current = null;
    }

    manualDisconnectRef.current = false;
    setReconnecting(false);

    console.log('Connecting to WebSocket:', url);
    const ws = new WebSocket(url);

    ws.onopen = async () => {
      console.log('WebSocket connected');
      setConnected(true);
      setReconnecting(false);

      // Reset reconnect delay on successful connection
      reconnectDelayRef.current = INITIAL_RECONNECT_DELAY;

      // Fetch and sync children state
      await fetchAndSyncChildren();

      // Add connection message
      const connectMessage: ChatMessage = {
        id: `msg-${messageIdRef.current++}`,
        timestamp: new Date().toISOString(),
        from: 'SYSTEM',
        to: 'CLIENT',
        content: 'Connected to Brain WebSocket',
        type: 'system',
      };
      setMessages((prev) => [...prev.slice(-999), connectMessage]);
    };

    ws.onmessage = (event) => {
      // Handle batched messages (multiple JSON objects separated by newlines)
      const messages = event.data.split('\n').filter((msg: string) => msg.trim());
      for (const msg of messages) {
        try {
          const data = JSON.parse(msg) as Event;
          console.log('WebSocket received:', data.type, data);
          handleEvent(data);
        } catch (err) {
          console.error('Failed to parse WebSocket message:', err, msg);
        }
      }
    };

    ws.onclose = (event) => {
      console.log('WebSocket disconnected, code:', event.code, 'reason:', event.reason);
      setConnected(false);
      wsRef.current = null;

      const disconnectMessage: ChatMessage = {
        id: `msg-${messageIdRef.current++}`,
        timestamp: new Date().toISOString(),
        from: 'SYSTEM',
        to: 'CLIENT',
        content: 'Disconnected from Brain WebSocket',
        type: 'error',
      };
      setMessages((prev) => [...prev.slice(-999), disconnectMessage]);

      // Attempt to reconnect unless manually disconnected
      if (!manualDisconnectRef.current) {
        scheduleReconnect();
      }
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    wsRef.current = ws;
  }, [url, handleEvent, fetchAndSyncChildren, scheduleReconnect]);

  const disconnect = useCallback(() => {
    manualDisconnectRef.current = true;
    setReconnecting(false);

    // Clear any pending reconnect
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
      reconnectTimeoutRef.current = null;
    }

    wsRef.current?.close();
    wsRef.current = null;
  }, []);

  const clearMessages = useCallback(() => {
    setMessages([]);
  }, []);

  // Auto-connect on mount
  useEffect(() => {
    connect();
    return () => {
      disconnect();
    };
  }, [connect, disconnect]);

  // Decay edge strengths over time
  useEffect(() => {
    const interval = setInterval(() => {
      setEdges((prev) =>
        prev.map((e) => ({
          ...e,
          strength: Math.max(0.1, e.strength * 0.99),
        }))
      );
    }, 1000);

    return () => clearInterval(interval);
  }, []);

  // Fade 'complete' status back to 'idle' and decay activity over time
  useEffect(() => {
    const interval = setInterval(() => {
      setNodes((prev) =>
        prev.map((n) => {
          // Decay activity level
          const newActivity = Math.max(0.1, n.activity * 0.95);

          // Fade complete status back to idle after activity drops below threshold
          const newStatus = n.status === 'complete' && newActivity < 0.2 ? 'idle' : n.status;

          return {
            ...n,
            activity: newActivity,
            status: newStatus,
          };
        })
      );
    }, 500);

    return () => clearInterval(interval);
  }, []);

  return {
    messages,
    nodes,
    edges,
    connected,
    reconnecting,
    connect,
    disconnect,
    clearMessages,
  };
}
