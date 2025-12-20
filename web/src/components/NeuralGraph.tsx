import { useEffect, useRef } from 'react';
import * as d3 from 'd3';
import { GraphNode, GraphEdge } from '../types/events';

interface NeuralGraphProps {
  nodes: GraphNode[];
  edges: GraphEdge[];
  onNodeClick?: (node: GraphNode) => void;
  width?: number;
  height?: number;
}

// Internal types for D3 simulation
interface SimNode extends d3.SimulationNodeDatum {
  id: string;
  type: 'brain' | 'child';
  activity: number;
  status: 'idle' | 'processing' | 'complete' | 'error';
}

interface SimLink extends d3.SimulationLinkDatum<SimNode> {
  strength: number;
  messageCount: number;
}

function getNodeColor(node: SimNode): string {
  if (node.type === 'brain') return '#ffd700';
  switch (node.status) {
    case 'processing':
      return '#00ff88';
    case 'complete':
      return '#0088ff';
    case 'error':
      return '#ff4444';
    default:
      return '#666688';
  }
}

function getGlowColor(node: SimNode): string {
  if (node.type === 'brain') return '#ffd700';
  switch (node.status) {
    case 'processing':
      return '#00ff88';
    case 'complete':
      return '#0088ff';
    case 'error':
      return '#ff4444';
    default:
      return '#444466';
  }
}

function getNodeRadius(node: SimNode): number {
  const baseRadius = node.type === 'brain' ? 15 : 10;
  return baseRadius + node.activity * 7.5;
}

function getEdgeWidth(edge: SimLink): number {
  return 1 + edge.strength * 6;
}

function getEdgeColor(edge: SimLink): string {
  const intensity = Math.floor(edge.strength * 255);
  return `rgb(${Math.floor(intensity * 0.3)}, ${Math.floor(intensity * 0.7)}, ${intensity})`;
}

export function NeuralGraph({
  nodes,
  edges,
  onNodeClick,
  width = 600,
  height = 400,
}: NeuralGraphProps) {
  const svgRef = useRef<SVGSVGElement>(null);
  const simulationRef = useRef<d3.Simulation<SimNode, SimLink> | null>(null);
  const nodesRef = useRef<SimNode[]>([]);
  const linksRef = useRef<SimLink[]>([]);

  // Initialize the graph once
  useEffect(() => {
    if (!svgRef.current) return;

    const svg = d3.select(svgRef.current);
    svg.selectAll('*').remove();

    // Create glow filter
    const defs = svg.append('defs');
    const filter = defs
      .append('filter')
      .attr('id', 'glow')
      .attr('x', '-50%')
      .attr('y', '-50%')
      .attr('width', '200%')
      .attr('height', '200%');

    filter
      .append('feGaussianBlur')
      .attr('stdDeviation', '3')
      .attr('result', 'coloredBlur');

    const feMerge = filter.append('feMerge');
    feMerge.append('feMergeNode').attr('in', 'coloredBlur');
    feMerge.append('feMergeNode').attr('in', 'SourceGraphic');

    // Create container groups (edges first so they're behind nodes)
    const g = svg.append('g').attr('class', 'graph-container');
    g.append('g').attr('class', 'edges');
    g.append('g').attr('class', 'nodes');
    g.append('g').attr('class', 'labels');

    // Initialize node positions
    nodesRef.current = nodes.map((n, i) => {
      if (n.type === 'brain') {
        return { ...n, x: width / 2, y: height / 2 };
      }
      const angle = (i - 1) * ((2 * Math.PI) / (nodes.length - 1));
      const radius = Math.min(width, height) * 0.35;
      return {
        ...n,
        x: width / 2 + Math.cos(angle) * radius,
        y: height / 2 + Math.sin(angle) * radius,
      };
    });

    // Initialize links - D3 will resolve string IDs to node references
    linksRef.current = edges.map((e) => ({
      source: typeof e.source === 'string' ? e.source : e.source.id,
      target: typeof e.target === 'string' ? e.target : e.target.id,
      strength: e.strength,
      messageCount: e.messageCount,
    })) as SimLink[];

    // Create force simulation
    const simulation = d3
      .forceSimulation<SimNode>(nodesRef.current)
      .force(
        'link',
        d3
          .forceLink<SimNode, SimLink>(linksRef.current)
          .id((d) => d.id)
          .distance(120)
          .strength(0.3)
      )
      .force('charge', d3.forceManyBody().strength(-200))
      .force('center', d3.forceCenter(width / 2, height / 2))
      .force('collision', d3.forceCollide<SimNode>().radius((d) => getNodeRadius(d) + 10));

    simulationRef.current = simulation;

    // Draw initial elements
    const edgeGroup = g.select('.edges');
    const nodeGroup = g.select('.nodes');
    const labelGroup = g.select('.labels');

    // Create edge lines
    edgeGroup
      .selectAll('line')
      .data(linksRef.current)
      .enter()
      .append('line')
      .attr('stroke-linecap', 'round');

    // Create node circles
    const nodeElements = nodeGroup
      .selectAll('circle')
      .data(nodesRef.current)
      .enter()
      .append('circle')
      .attr('filter', 'url(#glow)')
      .style('cursor', 'pointer')
      .call(
        d3
          .drag<SVGCircleElement, SimNode>()
          .on('start', (event, d) => {
            if (!event.active) simulation.alphaTarget(0.3).restart();
            d.fx = d.x;
            d.fy = d.y;
          })
          .on('drag', (event, d) => {
            d.fx = event.x;
            d.fy = event.y;
          })
          .on('end', (event, d) => {
            if (!event.active) simulation.alphaTarget(0);
            d.fx = null;
            d.fy = null;
          })
      );

    if (onNodeClick) {
      nodeElements.on('click', (_, d) => {
        const originalNode = nodes.find((n) => n.id === d.id);
        if (originalNode) onNodeClick(originalNode);
      });
    }

    // Create labels
    labelGroup
      .selectAll('text')
      .data(nodesRef.current)
      .enter()
      .append('text')
      .attr('text-anchor', 'middle')
      .attr('fill', '#aaaacc')
      .attr('font-size', '11px')
      .attr('font-family', 'sans-serif')
      .text((d) => (d.type === 'brain' ? 'BRAIN' : d.id.toUpperCase()));

    // Update positions on each tick
    simulation.on('tick', () => {
      edgeGroup
        .selectAll<SVGLineElement, SimLink>('line')
        .attr('x1', (d) => (d.source as SimNode).x ?? 0)
        .attr('y1', (d) => (d.source as SimNode).y ?? 0)
        .attr('x2', (d) => (d.target as SimNode).x ?? 0)
        .attr('y2', (d) => (d.target as SimNode).y ?? 0);

      nodeGroup
        .selectAll<SVGCircleElement, SimNode>('circle')
        .attr('cx', (d) => d.x ?? 0)
        .attr('cy', (d) => d.y ?? 0);

      labelGroup
        .selectAll<SVGTextElement, SimNode>('text')
        .attr('x', (d) => d.x ?? 0)
        .attr('y', (d) => (d.y ?? 0) + getNodeRadius(d) + 15);
    });

    // Initial styling update
    updateStyles();

    return () => {
      simulation.stop();
    };
  }, [width, height]); // Only reinitialize on size change

  // Update node/edge data when props change
  useEffect(() => {
    if (!simulationRef.current || !svgRef.current) return;

    const svg = d3.select(svgRef.current);
    const g = svg.select('.graph-container');
    const simulation = simulationRef.current;

    // Find new nodes that need to be added
    const existingNodeIds = new Set(nodesRef.current.map((n) => n.id));
    const newNodes = nodes.filter((n) => !existingNodeIds.has(n.id));

    // Find removed nodes
    const propNodeIds = new Set(nodes.map((n) => n.id));
    const removedNodeIds = nodesRef.current
      .filter((n) => !propNodeIds.has(n.id))
      .map((n) => n.id);

    // Update existing nodes (preserve positions)
    nodesRef.current.forEach((simNode) => {
      const propNode = nodes.find((n) => n.id === simNode.id);
      if (propNode) {
        simNode.activity = propNode.activity;
        simNode.status = propNode.status;
      }
    });

    // Remove nodes that are no longer in props
    if (removedNodeIds.length > 0) {
      nodesRef.current = nodesRef.current.filter((n) => !removedNodeIds.includes(n.id));
      linksRef.current = linksRef.current.filter((l) => {
        const sourceId = typeof l.source === 'string' ? l.source : (l.source as SimNode).id;
        const targetId = typeof l.target === 'string' ? l.target : (l.target as SimNode).id;
        return !removedNodeIds.includes(sourceId) && !removedNodeIds.includes(targetId);
      });
    }

    // Add new nodes with positions around the brain
    if (newNodes.length > 0) {
      const brainNode = nodesRef.current.find((n) => n.type === 'brain');
      const centerX = brainNode?.x ?? width / 2;
      const centerY = brainNode?.y ?? height / 2;

      newNodes.forEach((n) => {
        const angle = Math.random() * 2 * Math.PI;
        const radius = Math.min(width, height) * 0.3;
        const newSimNode: SimNode = {
          ...n,
          x: centerX + Math.cos(angle) * radius,
          y: centerY + Math.sin(angle) * radius,
        };
        nodesRef.current.push(newSimNode);
      });
    }

    // Find new edges that need to be added
    const existingEdgeKeys = new Set(
      linksRef.current.map((l) => {
        const sourceId = typeof l.source === 'string' ? l.source : (l.source as SimNode).id;
        const targetId = typeof l.target === 'string' ? l.target : (l.target as SimNode).id;
        return `${sourceId}-${targetId}`;
      })
    );

    const newEdges = edges.filter((e) => {
      const sourceId = typeof e.source === 'string' ? e.source : e.source.id;
      const targetId = typeof e.target === 'string' ? e.target : e.target.id;
      return !existingEdgeKeys.has(`${sourceId}-${targetId}`);
    });

    // Update existing edges
    linksRef.current.forEach((simLink) => {
      const sourceId = typeof simLink.source === 'string' ? simLink.source : (simLink.source as SimNode).id;
      const targetId = typeof simLink.target === 'string' ? simLink.target : (simLink.target as SimNode).id;
      const propEdge = edges.find((e) => {
        const eSourceId = typeof e.source === 'string' ? e.source : e.source.id;
        const eTargetId = typeof e.target === 'string' ? e.target : e.target.id;
        return eSourceId === sourceId && eTargetId === targetId;
      });
      if (propEdge) {
        simLink.strength = propEdge.strength;
        simLink.messageCount = propEdge.messageCount;
      }
    });

    // Add new edges
    if (newEdges.length > 0) {
      newEdges.forEach((e) => {
        const newSimLink: SimLink = {
          source: typeof e.source === 'string' ? e.source : e.source.id,
          target: typeof e.target === 'string' ? e.target : e.target.id,
          strength: e.strength,
          messageCount: e.messageCount,
        } as SimLink;
        linksRef.current.push(newSimLink);
      });
    }

    // If nodes or edges changed, update D3 elements
    if (newNodes.length > 0 || removedNodeIds.length > 0 || newEdges.length > 0) {
      // Update simulation with new data
      simulation.nodes(nodesRef.current);
      (simulation.force('link') as d3.ForceLink<SimNode, SimLink>)?.links(linksRef.current);

      // Rebind edge data
      const edgeSelection = g
        .select('.edges')
        .selectAll<SVGLineElement, SimLink>('line')
        .data(linksRef.current, (d) => {
          const sourceId = typeof d.source === 'string' ? d.source : (d.source as SimNode).id;
          const targetId = typeof d.target === 'string' ? d.target : (d.target as SimNode).id;
          return `${sourceId}-${targetId}`;
        });

      edgeSelection.exit().remove();

      edgeSelection
        .enter()
        .append('line')
        .attr('stroke-linecap', 'round');

      // Rebind node data
      const nodeSelection = g
        .select('.nodes')
        .selectAll<SVGCircleElement, SimNode>('circle')
        .data(nodesRef.current, (d) => d.id);

      nodeSelection.exit().remove();

      const newNodeElements = nodeSelection
        .enter()
        .append('circle')
        .attr('filter', 'url(#glow)')
        .style('cursor', 'pointer')
        .call(
          d3
            .drag<SVGCircleElement, SimNode>()
            .on('start', (event, d) => {
              if (!event.active) simulation.alphaTarget(0.3).restart();
              d.fx = d.x;
              d.fy = d.y;
            })
            .on('drag', (event, d) => {
              d.fx = event.x;
              d.fy = event.y;
            })
            .on('end', (event, d) => {
              if (!event.active) simulation.alphaTarget(0);
              d.fx = null;
              d.fy = null;
            })
        );

      if (onNodeClick) {
        newNodeElements.on('click', (_, d) => {
          const originalNode = nodes.find((n) => n.id === d.id);
          if (originalNode) onNodeClick(originalNode);
        });
      }

      // Rebind label data
      const labelSelection = g
        .select('.labels')
        .selectAll<SVGTextElement, SimNode>('text')
        .data(nodesRef.current, (d) => d.id);

      labelSelection.exit().remove();

      labelSelection
        .enter()
        .append('text')
        .attr('text-anchor', 'middle')
        .attr('fill', '#aaaacc')
        .attr('font-size', '11px')
        .attr('font-family', 'sans-serif')
        .text((d) => (d.type === 'brain' ? 'BRAIN' : d.id.toUpperCase()));

      // Restart simulation to position new nodes
      simulation.alpha(0.3).restart();
    }

    updateStyles();
  }, [nodes, edges, width, height, onNodeClick]);

  function updateStyles() {
    if (!svgRef.current) return;

    const svg = d3.select(svgRef.current);
    const g = svg.select('.graph-container');

    // Update edge styles
    g.select('.edges')
      .selectAll<SVGLineElement, SimLink>('line')
      .attr('stroke', (d) => getEdgeColor(d))
      .attr('stroke-width', (d) => getEdgeWidth(d))
      .attr('opacity', (d) => 0.4 + d.strength * 0.6);

    // Update node styles
    g.select('.nodes')
      .selectAll<SVGCircleElement, SimNode>('circle')
      .transition()
      .duration(300)
      .attr('r', (d) => getNodeRadius(d))
      .attr('fill', (d) => getNodeColor(d))
      .attr('stroke', (d) => getGlowColor(d))
      .attr('stroke-width', (d) => 2 + d.activity * 3)
      .attr('opacity', (d) => 0.7 + d.activity * 0.3);
  }

  return (
    <div style={styles.container}>
      <div style={styles.header}>
        <h3 style={styles.title}>Neural Network</h3>
        <div style={styles.legend}>
          <span style={styles.legendItem}>
            <span style={{ ...styles.legendDot, backgroundColor: '#ffd700' }} />
            Brain
          </span>
          <span style={styles.legendItem}>
            <span style={{ ...styles.legendDot, backgroundColor: '#00ff88' }} />
            Processing
          </span>
          <span style={styles.legendItem}>
            <span style={{ ...styles.legendDot, backgroundColor: '#0088ff' }} />
            Complete
          </span>
          <span style={styles.legendItem}>
            <span style={{ ...styles.legendDot, backgroundColor: '#666688' }} />
            Idle
          </span>
        </div>
      </div>
      <svg
        ref={svgRef}
        width={width}
        height={height}
        style={styles.svg}
        viewBox={`0 0 ${width} ${height}`}
      />
    </div>
  );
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
    flexWrap: 'wrap',
    gap: '8px',
  },
  title: {
    margin: 0,
    fontSize: '14px',
    fontWeight: 600,
    color: '#ffffff',
    textTransform: 'uppercase',
    letterSpacing: '1px',
  },
  legend: {
    display: 'flex',
    gap: '16px',
    fontSize: '11px',
    color: '#888899',
  },
  legendItem: {
    display: 'flex',
    alignItems: 'center',
    gap: '4px',
  },
  legendDot: {
    width: '8px',
    height: '8px',
    borderRadius: '50%',
  },
  svg: {
    backgroundColor: '#0f0f1a',
  },
};
