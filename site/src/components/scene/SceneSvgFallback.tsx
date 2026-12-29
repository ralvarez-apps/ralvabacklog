import { FLOW_SPECS, type FlowId, type SceneGraph, type SceneNode } from '../../data/architecture3d';
import type { BacklogState } from '../../data/data';
import { STATEGRID } from '../BrandMark';

function projectIso(pos: readonly [number, number, number]): [number, number] {
  const [x, y, z] = pos;
  return [(x - z) * 46 + 380, (x + z) * 21 - y * 40 + 232];
}

function stateClass(id: string): string {
  return id === 'pending' || id === 'active' || id === 'done' || id === 'archive' ? `scene-fallback__node--${id}` : '';
}

export function SceneSvgFallback({
  graph,
  selectedId,
  activeFlowId,
  activeStepIndex,
  stateCounts,
  onSelect,
}: {
  graph: SceneGraph;
  selectedId: string;
  activeFlowId: FlowId;
  activeStepIndex: number;
  stateCounts: Record<BacklogState, number>;
  onSelect: (id: string) => void;
}) {
  const nodeMap = new Map<string, SceneNode>(graph.nodes.map((n) => [n.id, n]));
  const flow = graph.id === 'states' ? FLOW_SPECS[activeFlowId] : null;
  const activeStep = flow ? flow.steps[activeStepIndex] : null;

  return (
    <svg className="scene-fallback" viewBox="0 0 760 450" role="img" aria-label={`${graph.title} isometric diagram`}>
      <defs>
        <pattern id="scene-grid" width="32" height="32" patternUnits="userSpaceOnUse">
          <circle cx="16" cy="16" r="1" className="scene-fallback__dot" />
        </pattern>
      </defs>

      <rect width="760" height="450" fill="url(#scene-grid)" />

      {graph.edges.map((edge) => {
        const from = nodeMap.get(edge.from);
        const to = nodeMap.get(edge.to);
        if (!from || !to) return null;
        const [x1, y1] = projectIso(from.pos);
        const [x2, y2] = projectIso(to.pos);
        const isHighlighted =
          selectedId === edge.from ||
          selectedId === edge.to ||
          (activeStep?.edgeFrom === edge.from && activeStep?.nodeId === edge.to);
        const toneClass =
          edge.tone === 'warn'
            ? 'scene-fallback__edge--warn'
            : edge.tone === 'muted'
              ? 'scene-fallback__edge--muted'
              : 'scene-fallback__edge--accent';
        return (
          <line
            key={`${edge.from}-${edge.to}`}
            x1={x1}
            y1={y1}
            x2={x2}
            y2={y2}
            className={`scene-fallback__edge ${toneClass}${isHighlighted ? ' scene-fallback__edge--active' : ''}`}
          />
        );
      })}

      {graph.nodes.map((node) => {
        const [cx, cy] = projectIso(node.pos);
        const isSelected = node.id === selectedId || activeStep?.nodeId === node.id;
        const isCore = node.kind === 'core';
        const isState = node.kind === 'state';
        const isResource = node.kind === 'resource';
        const isEntry = node.kind === 'entry';
        const count = isState ? stateCounts[node.id as BacklogState] : 0;
        const stack = Math.min(count, 5);

        return (
          // biome-ignore lint/a11y/useSemanticElements: SVG node group needs interactive selection inside the isometric graphic
          <g
            key={node.id}
            role="button"
            tabIndex={0}
            aria-label={isState ? `Select ${node.label}, ${count} items` : `Select ${node.label}`}
            aria-pressed={isSelected}
            transform={`translate(${cx}, ${cy})`}
            className={`scene-fallback__node scene-fallback__node--${node.kind} ${stateClass(node.id)}${isSelected ? ' scene-fallback__node--active' : ''}`}
            onClick={() => onSelect(node.id)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                onSelect(node.id);
              }
            }}
          >
            {isState && stack > 0 && (
              <g className="scene-fallback__cards" transform="translate(0, -10)">
                {Array.from({ length: stack }, (_, i) => (
                  <rect
                    // biome-ignore lint/suspicious/noArrayIndexKey: fixed decorative deck order
                    key={i}
                    x={-18 + i * 1.5}
                    y={-34 - i * 6}
                    width="36"
                    height="22"
                    className="scene-fallback__card"
                  />
                ))}
              </g>
            )}
            {isCore ? (
              <g transform="translate(-20, -31) scale(1.25)">
                <rect
                  x={STATEGRID.pending.x}
                  y={STATEGRID.pending.y}
                  width={STATEGRID.pending.width}
                  height={STATEGRID.pending.height}
                  className="scene-fallback__core-pending"
                />
                <polygon points={STATEGRID.active} className="scene-fallback__core-active" />
                {STATEGRID.done.map((bar) => (
                  <rect
                    key={bar.y}
                    x={bar.x}
                    y={bar.y}
                    width={bar.width}
                    height={bar.height}
                    className="scene-fallback__core-done"
                  />
                ))}
                <path d={STATEGRID.archive} className="scene-fallback__core-archive" />
              </g>
            ) : isState ? (
              <>
                <polygon points="0,-20 22,-10 22,10 0,20 -22,10 -22,-10" className="scene-fallback__hex-outer" />
                <text y="4" textAnchor="middle" className="scene-fallback__count">
                  {count}
                </text>
              </>
            ) : isResource ? (
              <polygon points="0,-16 15,-8 15,8 0,16 -15,8 -15,-8" className="scene-fallback__hex-outer" />
            ) : isEntry ? (
              <rect x="-14" y="-14" width="28" height="28" className="scene-fallback__hex-outer" />
            ) : (
              <polygon points="0,-14 16,0 0,14 -16,0" className="scene-fallback__hex-outer" />
            )}
            <text y={isState ? 36 : isCore ? 44 : 30} textAnchor="middle" className="scene-fallback__label">
              {node.shortLabel}
            </text>
          </g>
        );
      })}
    </svg>
  );
}
