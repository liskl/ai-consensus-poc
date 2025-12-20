// Event types matching the Go backend
export type EventType =
  | 'message'
  | 'node_update'
  | 'edge_update'
  | 'task_start'
  | 'task_end'
  | 'iteration'
  | 'error'
  | 'child_removed';

export type NodeStatus = 'idle' | 'processing' | 'complete' | 'error';
export type NodeType = 'brain' | 'child';

export interface Event {
  type: EventType;
  timestamp: string;
  data: MessageData | NodeUpdateData | EdgeUpdateData | TaskData | IterationData | ErrorData | ChildRemovedData;
}

export interface MessageData {
  from: string;
  to: string;
  content: string;
  metadata?: Record<string, string>;
}

export interface NodeUpdateData {
  node_id: string;
  node_type?: NodeType; // brain or child
  activity: number; // 0.0 to 1.0
  status: NodeStatus;
}

export interface ChildRemovedData {
  child_id: string;
  reason?: string;
}

export interface EdgeUpdateData {
  from: string;
  to: string;
  strength: number; // 0.0 to 1.0
  message_count: number;
}

export interface TaskData {
  task_id: string;
  prompt?: string;
  result?: string;
}

export interface IterationData {
  task_id: string;
  iteration: number;
  status: string;
}

export interface ErrorData {
  task_id?: string;
  error: string;
}

// Graph data structures for D3
export interface GraphNode {
  id: string;
  type: 'brain' | 'child';
  activity: number;
  status: NodeStatus;
  x?: number;
  y?: number;
  fx?: number | null;
  fy?: number | null;
}

export interface GraphEdge {
  source: string | GraphNode;
  target: string | GraphNode;
  strength: number;
  messageCount: number;
}

// Chat message for IRC-style log
export interface ChatMessage {
  id: string;
  timestamp: string;
  from: string;
  to: string;
  content: string;
  type: 'message' | 'system' | 'error';
}

// Task submission
export interface TaskRequest {
  prompt: string;
}

export interface TaskResponse {
  task_id: string;
  status: string;
  result?: string;
  error?: string;
  iterations?: number;
}

// Model configuration
export interface ModelInfo {
  id: string;
  name: string;
  description: string;
}

export interface RegisteredChild {
  child_id: string;
  url: string;
  model: string;
  registered_at: string;
  last_seen: string;
}

export interface ChildConfigRequest {
  model: string;
}

export interface ChildConfigResponse {
  status: string;
  child_id: string;
  model: string;
}
