import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';

import {
  FLOW_IDS,
  FLOW_SPECS,
  type FlowId,
  SCENE_GRAPHS,
  SCENE_TABS,
  type SceneMode,
  type SceneNode,
} from '../data/architecture3d';
import { type BacklogState, data } from '../data/data';
import { BrandMark } from './BrandMark';
import type { SceneCanvasHandle } from './scene/BacklogSceneCanvas';
import { SceneInspector } from './scene/SceneInspector';
import { SceneSvgFallback } from './scene/SceneSvgFallback';
import { TabBar } from './TabBar';

const BacklogSceneCanvas = lazy(() =>
  import('./scene/BacklogSceneCanvas').then((mod) => ({ default: mod.BacklogSceneCanvas })),
);

export function BacklogScene({ initialMode = 'states' }: { initialMode?: SceneMode }) {
  const [mode, setMode] = useState<SceneMode>(initialMode);
  const [flowId, setFlowId] = useState<FlowId>('start');
  const [stepIndex, setStepIndex] = useState(0);
  const [mounted, setMounted] = useState(false);
  const [webglOk, setWebglOk] = useState(true);
  const [playing, setPlaying] = useState(false);
  const controlRef = useRef<SceneCanvasHandle | null>(null);

  const graph = SCENE_GRAPHS[mode];
  const [selectedId, setSelectedId] = useState<string>(() => SCENE_GRAPHS[initialMode].nodes[0]?.id ?? 'pending');

  useEffect(() => {
    setMounted(true);
    const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (!prefersReduced) setPlaying(true);
  }, []);

  useEffect(() => {
    const first = SCENE_GRAPHS[mode].nodes[0];
    if (first) setSelectedId(first.id);
    setStepIndex(0);
  }, [mode]);

  const handleUnavailable = useCallback(() => setWebglOk(false), []);

  const flowSpec = graph.id === 'states' ? FLOW_SPECS[flowId] : null;
  const activeStep = graph.id === 'states' ? (flowSpec?.steps[stepIndex] ?? flowSpec?.steps[0] ?? null) : null;

  const selectedNode: SceneNode | undefined = useMemo(
    () => graph.nodes.find((n) => n.id === selectedId) ?? graph.nodes[0],
    [graph.nodes, selectedId],
  );

  const activeNodeId = selectedNode?.id ?? '';
  const activeStepNodeId = activeStep?.nodeId;

  const connections = useMemo(() => {
    const inbound = graph.edges.filter((e) => e.to === activeNodeId).map((e) => e.from);
    const outbound = graph.edges.filter((e) => e.from === activeNodeId).map((e) => e.to);
    return { inbound, outbound };
  }, [graph.edges, activeNodeId]);

  const svgFallback = (
    <SceneSvgFallback
      graph={graph}
      selectedId={activeNodeId}
      activeFlowId={flowId}
      activeStepIndex={stepIndex}
      stateCounts={data.stateCounts}
      onSelect={setSelectedId}
    />
  );

  const selectFlow = (id: FlowId) => {
    setFlowId(id);
    setStepIndex(0);
    const spec = FLOW_SPECS[id];
    const target = spec.steps[0]?.nodeId;
    if (target) setSelectedId(target);
  };

  return (
    <div className="scene-shell" id="explorer">
      <div className="scene-shell__bar">
        <TabBar
          items={SCENE_TABS}
          activeId={mode}
          onSelect={setMode}
          ariaLabel="Backlog explorer views"
          idPrefix="scene"
          layoutId="scene-tab-indicator"
          listClassName="scene-tabs"
          tabClassName="scene-tab"
          activeTabClassName="scene-tab--active"
        />

        <fieldset className="scene-controls">
          <legend className="sr-only">Viewport controls</legend>
          <button type="button" className="scene-ctrl-btn" onClick={() => setPlaying((p) => !p)}>
            {playing ? 'Pause' : 'Play'}
          </button>
          {mounted && webglOk && (
            <>
              <button
                type="button"
                className="scene-ctrl-btn"
                aria-label="Zoom in"
                onClick={() => controlRef.current?.zoom(0.84)}
              >
                +
              </button>
              <button
                type="button"
                className="scene-ctrl-btn"
                aria-label="Zoom out"
                onClick={() => controlRef.current?.zoom(1.2)}
              >
                −
              </button>
              <button type="button" className="scene-ctrl-btn" onClick={() => controlRef.current?.resetView()}>
                Reset
              </button>
            </>
          )}
        </fieldset>
      </div>

      {mode === 'states' && flowSpec && (
        <div className="scene-flow-bar">
          <span className="scene-flow-bar__label">Journey</span>
          <div className="scene-flow-pills">
            {FLOW_IDS.map((id) => {
              const spec = FLOW_SPECS[id];
              const active = flowId === id;
              return (
                <button
                  key={id}
                  type="button"
                  aria-pressed={active}
                  className={`filter-chip${active ? ' filter-chip--active' : ''}`}
                  onClick={() => selectFlow(id)}
                >
                  {spec.label}
                </button>
              );
            })}
          </div>
        </div>
      )}

      <div
        className="scene-shell__body"
        role="tabpanel"
        id={`scene-panel-${mode}`}
        aria-labelledby={`scene-tab-${mode}`}
      >
        <div className="scene-viewport">
          <div className="scene-viewport__badge" aria-hidden="true">
            <BrandMark size="sm" variant="bare" />
            <span>{mounted && webglOk ? 'Drag to orbit · real files' : 'Isometric blueprint'}</span>
          </div>

          {mounted && webglOk ? (
            <Suspense fallback={svgFallback}>
              <BacklogSceneCanvas
                graph={graph}
                selectedId={activeNodeId}
                activeFlowId={flowId}
                activeStepNodeId={activeStepNodeId}
                playing={playing}
                stateItems={data.backlogItems}
                stateCounts={data.stateCounts}
                onSelect={setSelectedId}
                onUnavailable={handleUnavailable}
                controlRef={controlRef}
              />
            </Suspense>
          ) : (
            svgFallback
          )}

          <div className="scene-legend" aria-hidden="true">
            {mode === 'states' ? (
              <>
                <span className="scene-legend__item">
                  <i className="scene-legend__swatch scene-legend__swatch--pending" />
                  pending
                </span>
                <span className="scene-legend__item">
                  <i className="scene-legend__swatch scene-legend__swatch--active" />
                  active
                </span>
                <span className="scene-legend__item">
                  <i className="scene-legend__swatch scene-legend__swatch--done" />
                  done
                </span>
                <span className="scene-legend__item">
                  <i className="scene-legend__swatch scene-legend__swatch--archive" />
                  archive
                </span>
              </>
            ) : (
              <>
                <span className="scene-legend__item">
                  <i className="scene-legend__swatch scene-legend__swatch--accent" />
                  core / entry
                </span>
                <span className="scene-legend__item">
                  <i className="scene-legend__swatch scene-legend__swatch--warn" />
                  warn / resource
                </span>
                <span className="scene-legend__item">
                  <i className="scene-legend__swatch scene-legend__swatch--muted" />
                  leaf / tool
                </span>
              </>
            )}
          </div>
        </div>

        {selectedNode && (
          <SceneInspector
            mode={mode}
            selectedNode={selectedNode}
            flowSpec={mode === 'states' ? flowSpec : null}
            stepIndex={stepIndex}
            connections={connections}
            stateItems={data.backlogItems}
            stateCounts={data.stateCounts}
            onSelectNode={setSelectedId}
            onSelectStep={(idx, nodeId) => {
              setStepIndex(idx);
              setSelectedId(nodeId);
            }}
          />
        )}
      </div>

      <fieldset className="scene-chips">
        <legend className="sr-only">Select diagram node</legend>
        {graph.nodes.map((node) => {
          const active = node.id === activeNodeId;
          const isState = node.kind === 'state';
          const stateCount = isState ? data.stateCounts[node.id as BacklogState] : null;
          return (
            <button
              key={node.id}
              type="button"
              aria-pressed={active}
              className={`arch-chip${active ? ' arch-chip--active' : ''}`}
              onClick={() => {
                setSelectedId(node.id);
                if (mode === 'states') {
                  const match = FLOW_IDS.find((id) => FLOW_SPECS[id].steps[0]?.nodeId === node.id);
                  if (match) {
                    setFlowId(match);
                    setStepIndex(0);
                  }
                }
              }}
            >
              {node.shortLabel}
              {stateCount !== null && <span className="arch-chip__count">{stateCount}</span>}
            </button>
          );
        })}
      </fieldset>
    </div>
  );
}
