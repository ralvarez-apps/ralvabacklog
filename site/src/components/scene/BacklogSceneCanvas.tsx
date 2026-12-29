import { useEffect, useRef } from 'react';
import type * as THREE_NS from 'three';

import { FLOW_SPECS, type FlowId, type SceneGraph } from '../../data/architecture3d';
import type { BacklogItem, BacklogState } from '../../data/data';
import { buildNodeEntry, disposeSceneResources, type SceneNodeEntry, setGridAppearance } from './sceneGeometry';
import { colorForNode, observeThemeChange, readScenePalette, type ScenePalette } from './sceneTheme';

export interface SceneCanvasHandle {
  resetView: () => void;
  zoom: (factor: number) => void;
}

interface CardEntry {
  stateId: BacklogState;
  item: BacklogItem | null;
  moreCount: number;
  canvas: HTMLCanvasElement;
  texture: THREE_NS.CanvasTexture;
  mesh: THREE_NS.Mesh;
  basePos: THREE_NS.Vector3;
  phase: number;
  tilt: number;
}

const MAX_CARDS_PER_STATE = 6;
const CARD_W = 512;
const CARD_H = 300;

function cssHex(value: number): string {
  return `#${value.toString(16).padStart(6, '0')}`;
}

function rgba(hex: string, alpha: number): string {
  const n = Number.parseInt(hex.slice(1), 16);
  return `rgba(${(n >> 16) & 255}, ${(n >> 8) & 255}, ${n & 255}, ${alpha})`;
}

function wrapLines(ctx: CanvasRenderingContext2D, text: string, maxWidth: number, maxLines: number): string[] {
  const words = text.split(/\s+/).filter(Boolean);
  const lines: string[] = [];
  let line = '';
  for (const word of words) {
    const next = line ? `${line} ${word}` : word;
    if (ctx.measureText(next).width <= maxWidth) {
      line = next;
      continue;
    }
    if (line) lines.push(line);
    line = word;
    if (lines.length === maxLines) break;
  }
  if (line && lines.length < maxLines) lines.push(line);
  if (lines.length === maxLines && words.length > 0) {
    const joined = lines.join(' ');
    if (joined.length < text.length) {
      const last = lines[maxLines - 1] ?? '';
      let trimmed = last;
      while (trimmed.length > 1 && ctx.measureText(`${trimmed}…`).width > maxWidth) {
        trimmed = trimmed.slice(0, -1);
      }
      lines[maxLines - 1] = `${trimmed.replace(/\s+$/g, '')}…`;
    }
  }
  return lines;
}

function paintCard(
  canvas: HTMLCanvasElement,
  entry: Pick<CardEntry, 'stateId' | 'item' | 'moreCount' | 'phase'>,
  palette: ScenePalette,
): void {
  const ctx = canvas.getContext('2d');
  if (!ctx) return;
  const stateColor =
    entry.stateId === 'pending'
      ? palette.pending
      : entry.stateId === 'active'
        ? palette.active
        : entry.stateId === 'done'
          ? palette.done
          : palette.archive;
  const stateCss = cssHex(stateColor);
  const bg = cssHex(palette.surface);
  const strong = cssHex(palette.strong);
  const muted = cssHex(palette.muted);
  const border = cssHex(palette.border);

  ctx.clearRect(0, 0, CARD_W, CARD_H);
  ctx.fillStyle = bg;
  ctx.beginPath();
  ctx.roundRect(4, 4, CARD_W - 8, CARD_H - 8, 18);
  ctx.fill();

  // Left state stripe.
  ctx.save();
  ctx.beginPath();
  ctx.roundRect(4, 4, CARD_W - 8, CARD_H - 8, 18);
  ctx.clip();
  ctx.fillStyle = stateCss;
  ctx.fillRect(4, 4, 18, CARD_H - 8);
  ctx.restore();

  ctx.lineWidth = 4;
  ctx.strokeStyle = rgba(stateCss, 0.85);
  ctx.beginPath();
  ctx.roundRect(6, 6, CARD_W - 12, CARD_H - 12, 16);
  ctx.stroke();

  const left = 44;
  const right = CARD_W - 30;

  ctx.textBaseline = 'alphabetic';
  if (entry.item) {
    const item = entry.item;
    ctx.font = '600 22px "JetBrains Mono", ui-monospace, monospace';
    ctx.fillStyle = stateCss;
    ctx.fillText(item.id, left, 52);

    ctx.font = '500 20px "JetBrains Mono", ui-monospace, monospace';
    ctx.fillStyle = muted;
    ctx.fillText(item.priority.toUpperCase(), left + 112, 52);

    ctx.textAlign = 'right';
    ctx.fillText(item.section, right, 52);
    ctx.textAlign = 'left';

    ctx.font = '600 31px Inter, ui-sans-serif, system-ui, sans-serif';
    ctx.fillStyle = strong;
    const lines = wrapLines(ctx, item.title, right - left, 3);
    lines.forEach((line, i) => {
      ctx.fillText(line, left, 112 + i * 40);
    });

    ctx.font = '500 18px "JetBrains Mono", ui-monospace, monospace';
    ctx.fillStyle = muted;
    ctx.fillText(`${entry.stateId}/ · ${item.resolution || 'item'}.md`, left, 266);
  } else {
    ctx.font = '700 64px Inter, ui-sans-serif, system-ui, sans-serif';
    ctx.fillStyle = stateCss;
    ctx.fillText(`+${entry.moreCount}`, left, 140);
    ctx.font = '500 22px "JetBrains Mono", ui-monospace, monospace';
    ctx.fillStyle = muted;
    ctx.fillText(`more files in ${entry.stateId}/`, left, 184);
    ctx.font = '500 18px "JetBrains Mono", ui-monospace, monospace';
    ctx.fillStyle = border;
    ctx.fillText('docs/backlog/', left, 266);
  }
}

export function BacklogSceneCanvas({
  graph,
  selectedId,
  activeFlowId,
  activeStepNodeId,
  playing,
  stateItems,
  stateCounts,
  onSelect,
  onUnavailable,
  controlRef,
}: {
  graph: SceneGraph;
  selectedId: string;
  activeFlowId: FlowId;
  activeStepNodeId?: string;
  playing: boolean;
  stateItems: BacklogItem[];
  stateCounts: Record<BacklogState, number>;
  onSelect: (id: string) => void;
  onUnavailable: () => void;
  controlRef: React.RefObject<SceneCanvasHandle | null>;
}) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const labelsRef = useRef<Map<string, HTMLSpanElement>>(new Map());
  const selectedRef = useRef(selectedId);
  const activeStepNodeRef = useRef(activeStepNodeId);
  const playingRef = useRef(playing);
  const flowIdRef = useRef(activeFlowId);
  const onSelectRef = useRef(onSelect);
  const onUnavailableRef = useRef(onUnavailable);

  selectedRef.current = selectedId;
  activeStepNodeRef.current = activeStepNodeId;
  playingRef.current = playing;
  flowIdRef.current = activeFlowId;
  onSelectRef.current = onSelect;
  onUnavailableRef.current = onUnavailable;

  useEffect(() => {
    const host = hostRef.current;
    const canvas = canvasRef.current;
    if (!host || !canvas) return;

    const testCtx =
      canvas.getContext('webgl2', { antialias: true, alpha: false }) ??
      canvas.getContext('webgl', { antialias: true, alpha: false });
    if (!testCtx) {
      onUnavailableRef.current();
      return;
    }

    let disposed = false;
    let rafId = 0;
    let inView = true;
    let docVisible = !document.hidden;
    const cleanupFns: Array<() => void> = [];

    (async () => {
      const THREE = await import('three');
      const { OrbitControls } = await import('three/examples/jsm/controls/OrbitControls.js');
      if (disposed) return;

      let renderer: THREE_NS.WebGLRenderer;
      try {
        renderer = new THREE.WebGLRenderer({
          canvas,
          context: testCtx as WebGLRenderingContext,
          antialias: true,
          powerPreference: 'high-performance',
        });
      } catch {
        onUnavailableRef.current();
        return;
      }

      const handleContextLost = (e: Event) => {
        e.preventDefault();
        if (!disposed) onUnavailableRef.current();
      };
      canvas.addEventListener('webglcontextlost', handleContextLost, false);
      cleanupFns.push(() => canvas.removeEventListener('webglcontextlost', handleContextLost));

      let palette = readScenePalette(THREE);
      renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
      renderer.setClearColor(palette.bg, 1);

      const scene = new THREE.Scene();
      scene.fog = new THREE.FogExp2(palette.bg, 0.032);

      const camera = new THREE.PerspectiveCamera(
        40,
        Math.max(host.clientWidth, 1) / Math.max(host.clientHeight, 1),
        0.1,
        90,
      );
      camera.position.set(graph.cameraPos[0], graph.cameraPos[1], graph.cameraPos[2]);

      const controls = new OrbitControls(camera, canvas);
      controls.target.set(graph.target[0], graph.target[1], graph.target[2]);
      controls.enableDamping = true;
      controls.dampingFactor = 0.065;
      controls.enablePan = false;
      controls.enableZoom = false;
      controls.minDistance = 6;
      controls.maxDistance = 22;
      controls.maxPolarAngle = Math.PI * 0.47;
      controls.minPolarAngle = 0.22;
      controls.autoRotate = false;
      controls.autoRotateSpeed = 0.3;
      controls.update();

      const initialCamera = camera.position.clone();
      const initialTarget = controls.target.clone();

      controlRef.current = {
        resetView: () => {
          camera.position.copy(initialCamera);
          controls.target.copy(initialTarget);
          controls.update();
          renderer.render(scene, camera);
        },
        zoom: (factor: number) => {
          const offset = camera.position.clone().sub(controls.target);
          const nextLen = THREE.MathUtils.clamp(offset.length() * factor, controls.minDistance, controls.maxDistance);
          offset.setLength(nextLen);
          camera.position.copy(controls.target).add(offset);
          controls.update();
          renderer.render(scene, camera);
        },
      };

      const ambient = new THREE.AmbientLight(0xffffff, palette.isDark ? 0.62 : 0.95);
      const keyLight = new THREE.DirectionalLight(0xffffff, palette.isDark ? 1.2 : 0.95);
      keyLight.position.set(8, 13, 8);
      const rimLight = new THREE.DirectionalLight(palette.accent, palette.isDark ? 0.85 : 0.4);
      rimLight.position.set(-9, 5, -8);
      scene.add(ambient, keyLight, rimLight);

      const gridHelper = new THREE.GridHelper(22, 22, palette.border, palette.border);
      gridHelper.position.y = -0.42;
      setGridAppearance(THREE, gridHelper.material, palette.isDark ? 0.26 : 0.3, palette.border);
      scene.add(gridHelper);

      const ringRadius = graph.id === 'states' ? 4.9 : graph.id === 'mcp' ? 4.4 : 4.2;
      const ringGeo = new THREE.RingGeometry(ringRadius - 0.025, ringRadius + 0.025, 72);
      ringGeo.rotateX(-Math.PI / 2);
      const ringMat = new THREE.MeshBasicMaterial({
        color: palette.accent,
        transparent: true,
        opacity: palette.isDark ? 0.24 : 0.28,
        side: THREE.DoubleSide,
      });
      const floorRing = new THREE.Mesh(ringGeo, ringMat);
      floorRing.position.y = gridHelper.position.y + 0.02;
      scene.add(floorRing);

      const geometries: THREE_NS.BufferGeometry[] = [ringGeo];
      const materials: THREE_NS.Material[] = [ringMat];
      const pickables: THREE_NS.Object3D[] = [];
      const nodesById = new Map<string, SceneNodeEntry>();

      for (const node of graph.nodes) {
        const entry = buildNodeEntry(THREE, node, palette, geometries, materials, pickables);
        scene.add(entry.group);
        nodesById.set(node.id, entry);
      }

      // State docks carry real backlog items as fanned billboard cards.
      const cardEntries: CardEntry[] = [];
      if (graph.id === 'states') {
        const cardGeo = new THREE.PlaneGeometry(1.22, 0.715);
        geometries.push(cardGeo);
        for (const node of graph.nodes) {
          if (node.kind !== 'state') continue;
          const stateId = node.id as BacklogState;
          const items = stateItems.filter((item) => item.state === stateId);
          const count = stateCounts[stateId] ?? items.length;
          const shown = items.slice(0, MAX_CARDS_PER_STATE);
          const cards: Array<{ item: BacklogItem | null; more: number }> = shown.map((item) => ({
            item,
            more: 0,
          }));
          if (count > shown.length) cards.push({ item: null, more: count - shown.length });

          const center = (cards.length - 1) / 2;
          cards.forEach((card, i) => {
            const cardCanvas = document.createElement('canvas');
            cardCanvas.width = CARD_W;
            cardCanvas.height = CARD_H;
            const texture = new THREE.CanvasTexture(cardCanvas);
            texture.colorSpace = THREE.SRGBColorSpace;
            texture.anisotropy = 4;
            const mat = new THREE.MeshBasicMaterial({
              map: texture,
              transparent: true,
              side: THREE.DoubleSide,
              toneMapped: false,
              depthWrite: false,
            });
            materials.push(mat);
            const mesh = new THREE.Mesh(cardGeo, mat);
            mesh.userData = { nodeId: stateId };
            mesh.renderOrder = 2;
            pickables.push(mesh);
            scene.add(mesh);
            const phase = card.item ? card.item.id.charCodeAt(0) * 0.08 : 1.7;
            const basePos = new THREE.Vector3(
              node.pos[0] + (i - center) * 0.64,
              node.pos[1] + 1.02 + Math.abs(i - center) * 0.1 + (i % 2) * 0.08,
              node.pos[2] - i * 0.07,
            );
            const entry: CardEntry = {
              stateId,
              item: card.item,
              moreCount: card.more,
              canvas: cardCanvas,
              texture,
              mesh,
              basePos,
              phase,
              tilt: (i - center) * 0.045,
            };
            paintCard(cardCanvas, entry, palette);
            texture.needsUpdate = true;
            cardEntries.push(entry);
          });
        }
      }

      interface EdgeEntry {
        from: string;
        to: string;
        tone: 'accent' | 'muted' | 'warn';
        curve: THREE_NS.QuadraticBezierCurve3;
        lineMat: THREE_NS.LineBasicMaterial;
        pulse: THREE_NS.Mesh;
        pulseMat: THREE_NS.MeshBasicMaterial;
        speed: number;
        offset: number;
      }

      const edges: EdgeEntry[] = [];
      const pulseGeo = new THREE.SphereGeometry(0.062, 12, 12);
      geometries.push(pulseGeo);
      const edgeCurve = (fromPos: THREE_NS.Vector3, toPos: THREE_NS.Vector3): THREE_NS.QuadraticBezierCurve3 => {
        const mid = fromPos.clone().lerp(toPos, 0.5);
        mid.y += 0.55 + Math.min(0.6, fromPos.distanceTo(toPos) * 0.08);
        return new THREE.QuadraticBezierCurve3(fromPos, mid, toPos);
      };

      graph.edges.forEach((edge, idx) => {
        const from = nodesById.get(edge.from);
        const to = nodesById.get(edge.to);
        if (!from || !to) return;
        const curve = edgeCurve(from.group.position, to.group.position);
        const lineGeo = new THREE.BufferGeometry().setFromPoints(curve.getPoints(28));
        const tone = edge.tone ?? 'accent';
        const lineColor = tone === 'warn' ? palette.warn : tone === 'muted' ? palette.border : palette.accent;
        const lineMat = new THREE.LineBasicMaterial({
          color: lineColor,
          transparent: true,
          opacity: tone === 'muted' ? 0.36 : 0.62,
        });
        scene.add(new THREE.Line(lineGeo, lineMat));

        const pulseMat = new THREE.MeshBasicMaterial({
          color: tone === 'warn' ? palette.warn : palette.accentHover,
          transparent: true,
          opacity: 0.88,
        });
        const pulse = new THREE.Mesh(pulseGeo, pulseMat);
        scene.add(pulse);
        geometries.push(lineGeo);
        materials.push(lineMat, pulseMat);
        edges.push({
          from: edge.from,
          to: edge.to,
          tone,
          curve,
          lineMat,
          pulse,
          pulseMat,
          speed: 0.3 + (idx % 4) * 0.055,
          offset: (idx * 0.19) % 1,
        });
      });

      const flowOrbGeo = new THREE.SphereGeometry(0.16, 18, 18);
      const flowOrbMat = new THREE.MeshBasicMaterial({ color: palette.accentHover });
      const flowOrb = new THREE.Mesh(flowOrbGeo, flowOrbMat);
      flowOrb.visible = false;
      scene.add(flowOrb);
      geometries.push(flowOrbGeo);
      materials.push(flowOrbMat);

      const repaintCards = () => {
        for (const card of cardEntries) {
          paintCard(card.canvas, card, palette);
          card.texture.needsUpdate = true;
        }
      };

      cleanupFns.push(
        observeThemeChange(() => {
          palette = readScenePalette(THREE);
          renderer.setClearColor(palette.bg, 1);
          scene.fog = new THREE.FogExp2(palette.bg, 0.032);
          ambient.intensity = palette.isDark ? 0.62 : 0.95;
          keyLight.intensity = palette.isDark ? 1.2 : 0.95;
          rimLight.color.setHex(palette.accent);
          rimLight.intensity = palette.isDark ? 0.85 : 0.4;
          setGridAppearance(THREE, gridHelper.material, palette.isDark ? 0.26 : 0.3, palette.border);
          ringMat.color.setHex(palette.accent);
          ringMat.opacity = palette.isDark ? 0.24 : 0.28;
          flowOrbMat.color.setHex(palette.accentHover);

          for (const entry of nodesById.values()) {
            const c = colorForNode(entry.node, palette);
            entry.bodyMat.color.setHex(palette.surface);
            entry.bodyMat.emissive.setHex(c);
            entry.bodyMat.emissiveIntensity = entry.kind === 'core' || entry.kind === 'state' ? 0.24 : 0.07;
            entry.edgeMat.color.setHex(c);
            entry.edgeMat.opacity = entry.kind === 'core' || entry.kind === 'state' ? 0.92 : 0.6;
            for (const mat of entry.accentMats) {
              mat.color.setHex(palette.accent);
              mat.emissive.setHex(palette.accent);
              mat.emissiveIntensity = palette.isDark ? 0.58 : 0.22;
            }
          }
          for (const e of edges) {
            e.lineMat.color.setHex(
              e.tone === 'warn' ? palette.warn : e.tone === 'muted' ? palette.border : palette.accent,
            );
            e.pulseMat.color.setHex(e.tone === 'warn' ? palette.warn : palette.accentHover);
          }
          repaintCards();
          renderer.render(scene, camera);
        }),
      );

      const raycaster = new THREE.Raycaster();
      const pointer = new THREE.Vector2();
      let downX = 0;
      let downY = 0;

      const onPointerDown = (e: PointerEvent) => {
        downX = e.clientX;
        downY = e.clientY;
      };
      const onPointerUp = (e: PointerEvent) => {
        if (Math.hypot(e.clientX - downX, e.clientY - downY) > 6) return;
        const rect = canvas.getBoundingClientRect();
        pointer.x = ((e.clientX - rect.left) / rect.width) * 2 - 1;
        pointer.y = -((e.clientY - rect.top) / rect.height) * 2 + 1;
        raycaster.setFromCamera(pointer, camera);
        const hits = raycaster.intersectObjects(pickables, false);
        const hitId = hits[0]?.object?.userData?.nodeId;
        if (typeof hitId === 'string') onSelectRef.current(hitId);
      };
      canvas.addEventListener('pointerdown', onPointerDown);
      canvas.addEventListener('pointerup', onPointerUp);
      cleanupFns.push(() => {
        canvas.removeEventListener('pointerdown', onPointerDown);
        canvas.removeEventListener('pointerup', onPointerUp);
      });

      const resize = () => {
        const w = Math.max(host.clientWidth, 1);
        const h = Math.max(host.clientHeight, 1);
        camera.aspect = w / h;
        camera.updateProjectionMatrix();
        renderer.setSize(w, h, false);
        renderer.render(scene, camera);
      };
      resize();
      const ro = new ResizeObserver(resize);
      ro.observe(host);
      cleanupFns.push(() => ro.disconnect());

      const io = new IntersectionObserver(
        (entries) => {
          inView = entries.some((entry) => entry.isIntersecting);
        },
        { threshold: 0.05 },
      );
      io.observe(host);
      cleanupFns.push(() => io.disconnect());

      const onVisibility = () => {
        docVisible = !document.hidden;
      };
      document.addEventListener('visibilitychange', onVisibility);
      cleanupFns.push(() => document.removeEventListener('visibilitychange', onVisibility));

      let elapsed = 0;
      let lastTime = performance.now();
      const projVec = new THREE.Vector3();

      const updateProjectedLabels = () => {
        const w = host.clientWidth;
        const h = host.clientHeight;
        if (w <= 0 || h <= 0) return;
        const activeId = selectedRef.current;
        const stepId = activeStepNodeRef.current;

        nodesById.forEach((entry, id) => {
          const el = labelsRef.current.get(id);
          if (!el) return;
          const yOff = entry.kind === 'state' ? 2.45 : entry.kind === 'core' ? 0.86 : 0.56;
          projVec.set(entry.group.position.x, entry.group.position.y + yOff, entry.group.position.z);
          projVec.project(camera);
          const visible = projVec.z >= -1 && projVec.z <= 1;
          const x = (projVec.x * 0.5 + 0.5) * w;
          const y = (-projVec.y * 0.5 + 0.5) * h;
          el.style.transform = `translate3d(${x.toFixed(1)}px, ${y.toFixed(1)}px, 0) translate(-50%, -100%)`;
          el.style.opacity = visible ? '1' : '0';
          el.classList.toggle('is-active', id === activeId || id === stepId);
        });
      };

      const renderFrame = (now: number) => {
        const dt = Math.min((now - lastTime) / 1000, 0.05);
        lastTime = now;

        const isActive = playingRef.current && inView && docVisible;
        if (isActive) elapsed += dt;
        controls.autoRotate = isActive;
        const selected = selectedRef.current;
        const flowSpec = graph.id === 'states' ? FLOW_SPECS[flowIdRef.current] : null;
        const activeStep = flowSpec ? flowSpec.steps[0] : null;

        nodesById.forEach((entry, id) => {
          const isSelected = id === selected || activeStep?.nodeId === id;
          const targetIntensity = isSelected ? 0.62 : entry.kind === 'core' || entry.kind === 'state' ? 0.24 : 0.07;
          entry.bodyMat.emissiveIntensity += (targetIntensity - entry.bodyMat.emissiveIntensity) * 0.14;
          entry.edgeMat.opacity +=
            ((isSelected ? 1 : entry.kind === 'core' || entry.kind === 'state' ? 0.92 : 0.5) - entry.edgeMat.opacity) *
            0.14;

          if (entry.innerGroup) {
            entry.innerGroup.rotation.y = elapsed * 0.42;
            entry.innerGroup.position.y = Math.sin(elapsed * 1.3) * 0.05;
          } else if (entry.kind !== 'state' && isActive) {
            entry.group.position.y = entry.baseY + Math.sin(elapsed * 1.05 + entry.group.position.x * 0.8) * 0.03;
          }
        });

        for (const card of cardEntries) {
          const lift = card.stateId === selected ? 0.14 : 0;
          const bob = isActive ? Math.sin(elapsed * 0.9 + card.phase) * 0.022 : 0;
          card.mesh.position.set(card.basePos.x, card.basePos.y + lift + bob, card.basePos.z);
          card.mesh.quaternion.copy(camera.quaternion);
          card.mesh.rotateZ(card.tilt);
        }

        for (const e of edges) {
          const connected =
            e.from === selected ||
            e.to === selected ||
            (activeStep?.edgeFrom === e.from && activeStep?.nodeId === e.to);
          e.lineMat.opacity = connected ? 0.95 : e.tone === 'muted' ? 0.24 : 0.42;
          e.pulse.visible = connected || e.tone === 'accent';
          e.curve.getPoint((elapsed * e.speed + e.offset) % 1, e.pulse.position);
        }

        if (flowSpec && activeStep) {
          const toNode = nodesById.get(activeStep.nodeId);
          const fromNode = activeStep.edgeFrom ? nodesById.get(activeStep.edgeFrom) : undefined;
          if (toNode && fromNode) {
            const cycle = 2.1;
            const t = (elapsed % cycle) / cycle;
            const eased = t < 0.5 ? 2 * t * t : 1 - (-2 * t + 2) ** 2 / 2;
            const curve = edgeCurve(fromNode.group.position, toNode.group.position);
            curve.getPoint(eased, flowOrb.position);
            flowOrb.visible = true;
          } else if (toNode) {
            flowOrb.position.copy(toNode.group.position);
            flowOrb.position.y += 0.7 + Math.sin(elapsed * 2.4) * 0.12;
            flowOrb.visible = true;
          }
          flowOrbMat.color.setHex(activeStep.tone === 'warn' ? palette.warn : palette.accentHover);
        } else {
          flowOrb.visible = false;
        }

        controls.update();
        renderer.render(scene, camera);
        updateProjectedLabels();
        rafId = requestAnimationFrame(renderFrame);
      };

      rafId = requestAnimationFrame(renderFrame);

      cleanupFns.push(() => {
        cancelAnimationFrame(rafId);
        controls.dispose();
        for (const card of cardEntries) card.texture.dispose();
        disposeSceneResources(geometries, materials);
        renderer.dispose();
      });
    })();

    return () => {
      disposed = true;
      controlRef.current = null;
      for (const fn of cleanupFns) fn();
    };
  }, [graph, controlRef, stateItems, stateCounts]);

  return (
    <div ref={hostRef} className="scene-canvas-wrap">
      <canvas
        ref={canvasRef}
        className="scene-canvas"
        role="img"
        aria-label={`Interactive 3D diagram: ${graph.title}. Use the node buttons below for keyboard navigation.`}
      />
      <div className="scene-labels" aria-hidden="true">
        {graph.nodes.map((node) => (
          <span
            key={node.id}
            ref={(el) => {
              if (el) labelsRef.current.set(node.id, el);
              else labelsRef.current.delete(node.id);
            }}
            className={`scene-node-tag scene-node-tag--${node.kind} scene-node-tag--id-${node.id.replace(/[^a-z0-9]+/g, '-')}`}
          >
            {node.shortLabel}
          </span>
        ))}
      </div>
    </div>
  );
}
