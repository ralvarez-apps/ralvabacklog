import type * as THREE_NS from 'three';

import type { NodeKind, SceneNode } from '../../data/architecture3d';

export interface ScenePalette {
  bg: number;
  surface: number;
  strong: number;
  accent: number;
  accentHover: number;
  warn: number;
  border: number;
  muted: number;
  pending: number;
  active: number;
  done: number;
  archive: number;
  isDark: boolean;
}

const FALLBACK = {
  dark: {
    bg: '#070c0a',
    surface: '#111815',
    strong: '#eef6f1',
    accent: '#34d399',
    accentHover: '#6ee7b7',
    warn: '#fbbf24',
    border: '#3b4a43',
    muted: '#9db0a6',
    pending: '#fbbf24',
    active: '#34d399',
    done: '#60a5fa',
    archive: '#94a3b8',
  },
  light: {
    bg: '#eeebe2',
    surface: '#ffffff',
    strong: '#12201a',
    accent: '#047857',
    accentHover: '#065f46',
    warn: '#b45309',
    border: '#b9b4a4',
    muted: '#4b5d54',
    pending: '#b45309',
    active: '#047857',
    done: '#1d4ed8',
    archive: '#5b6b77',
  },
} as const;

export function readScenePalette(THREE: typeof THREE_NS): ScenePalette {
  const root = document.documentElement;
  const style = getComputedStyle(root);
  const isDark = root.getAttribute('data-theme') !== 'light';
  const fb = isDark ? FALLBACK.dark : FALLBACK.light;

  const toHex = (prop: string, fallback: string) => {
    const raw = style.getPropertyValue(prop).trim() || fallback;
    try {
      return new THREE.Color(raw).getHex();
    } catch {
      return new THREE.Color(fallback).getHex();
    }
  };

  return {
    bg: toHex('--surface-sunken', fb.bg),
    surface: toHex('--surface-raised', fb.surface),
    strong: toHex('--text-strong', fb.strong),
    accent: toHex('--accent-solid', fb.accent),
    accentHover: toHex('--accent-hover', fb.accentHover),
    warn: toHex('--warn-solid', fb.warn),
    border: toHex('--border-control', fb.border),
    muted: toHex('--text-muted', fb.muted),
    pending: toHex('--state-pending', fb.pending),
    active: toHex('--state-active', fb.active),
    done: toHex('--state-done', fb.done),
    archive: toHex('--state-archive', fb.archive),
    isDark,
  };
}

export function colorForNode(node: Pick<SceneNode, 'kind' | 'id'>, palette: ScenePalette): number {
  if (node.kind === 'state') {
    switch (node.id) {
      case 'pending':
        return palette.pending;
      case 'active':
        return palette.active;
      case 'done':
        return palette.done;
      case 'archive':
        return palette.archive;
      default:
        return palette.accent;
    }
  }
  return colorForNodeKind(node.kind, palette);
}

export function colorForNodeKind(kind: NodeKind, palette: ScenePalette): number {
  switch (kind) {
    case 'core':
      return palette.accent;
    case 'entry':
      return palette.accentHover;
    case 'module':
      return palette.accent;
    case 'tool':
      return palette.accent;
    case 'resource':
      return palette.warn;
    default:
      return palette.border;
  }
}

export function observeThemeChange(onChange: () => void): () => void {
  const observer = new MutationObserver(onChange);
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  return () => observer.disconnect();
}
