import type { FlowSpec, SceneMode, SceneNode } from '../../data/architecture3d';
import type { BacklogItem, BacklogState } from '../../data/data';
import { BrandMark } from '../BrandMark';

const STATE_IDS = new Set(['pending', 'active', 'done', 'archive']);

export function SceneInspector({
  mode,
  selectedNode,
  flowSpec,
  stepIndex,
  connections,
  stateItems,
  stateCounts,
  onSelectNode,
  onSelectStep,
}: {
  mode: SceneMode;
  selectedNode: SceneNode;
  flowSpec: FlowSpec | null;
  stepIndex: number;
  connections: { inbound: string[]; outbound: string[] };
  stateItems: BacklogItem[];
  stateCounts: Record<BacklogState, number>;
  onSelectNode: (id: string) => void;
  onSelectStep: (idx: number, nodeId: string) => void;
}) {
  const isState = selectedNode.kind === 'state' && STATE_IDS.has(selectedNode.id);
  const stateId = isState ? (selectedNode.id as BacklogState) : null;
  const items = stateId ? stateItems.filter((item) => item.state === stateId) : [];
  const count = stateId ? stateCounts[stateId] : 0;

  return (
    <aside className="scene-inspector" aria-live="polite">
      <div className="scene-inspector__head">
        <BrandMark size="md" variant="emblem" />
        <div>
          <div className="scene-inspector__layer">{selectedNode.layer}</div>
          <h3 className="scene-inspector__title">{selectedNode.label}</h3>
        </div>
      </div>

      <p className="scene-inspector__desc">{selectedNode.summary}</p>

      {selectedNode.source && <div className="scene-inspector__source">{selectedNode.source}</div>}

      {mode === 'states' && flowSpec && (
        <div className="scene-steps">
          <div className="scene-steps__caption">Journey · {flowSpec.caption}</div>
          <ol className="scene-steps__list">
            {flowSpec.steps.map((step, idx) => {
              const isCurrent = idx === stepIndex;
              return (
                <li key={step.title}>
                  <button
                    type="button"
                    aria-current={isCurrent ? 'step' : undefined}
                    className={`scene-step${isCurrent ? ' scene-step--active' : ''}${step.tone === 'warn' ? ' scene-step--warn' : ''}`}
                    onClick={() => onSelectStep(idx, step.nodeId)}
                  >
                    <span className="scene-step__title">{step.title}</span>
                    {isCurrent && <span className="scene-step__detail">{step.detail}</span>}
                  </button>
                </li>
              );
            })}
          </ol>
        </div>
      )}

      {stateId ? (
        <div className="scene-items">
          <div className="scene-items__head">
            <span className="scene-items__label">Files in {selectedNode.label}</span>
            <span className={`scene-items__count scene-items__count--${stateId}`}>{count}</span>
          </div>
          {items.length > 0 ? (
            <>
              {/* biome-ignore lint/a11y/noNoninteractiveTabindex: scrollable item list must be keyboard-reachable */}
              <ul className="scene-items__list" tabIndex={0}>
                {items.map((item) => (
                  <li key={item.id} className="scene-item">
                    <span className="scene-item__id">{item.id}</span>
                    <span className="scene-item__prio">{item.priority}</span>
                    <span className="scene-item__title">{item.title}</span>
                  </li>
                ))}
              </ul>
            </>
          ) : (
            <p className="scene-items__empty">
              No files in <code>{selectedNode.label}</code> right now. Real state folders: empty is a valid state.
            </p>
          )}
        </div>
      ) : (
        <div className="scene-links">
          {connections.inbound.length > 0 && (
            <div className="scene-links__group">
              <span className="scene-links__label">Inbound</span>
              <div className="scene-links__chips">
                {connections.inbound.map((id) => (
                  <button key={id} type="button" className="scene-mini-chip" onClick={() => onSelectNode(id)}>
                    {id}
                  </button>
                ))}
              </div>
            </div>
          )}
          {connections.outbound.length > 0 && (
            <div className="scene-links__group">
              <span className="scene-links__label">Targets</span>
              <div className="scene-links__chips">
                {connections.outbound.map((id) => (
                  <button key={id} type="button" className="scene-mini-chip" onClick={() => onSelectNode(id)}>
                    {id}
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </aside>
  );
}
