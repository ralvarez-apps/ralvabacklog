import type * as THREE_NS from 'three';

import type { NodeKind, SceneNode } from '../../data/architecture3d';
import { colorForNode, type ScenePalette } from './sceneTheme';

export interface SceneNodeEntry {
  id: string;
  node: SceneNode;
  kind: NodeKind;
  group: THREE_NS.Group;
  bodyMat: THREE_NS.MeshStandardMaterial;
  edgeMat: THREE_NS.LineBasicMaterial;
  accentMats: THREE_NS.MeshStandardMaterial[];
  innerGroup?: THREE_NS.Group;
  coreMesh?: THREE_NS.Mesh;
  baseY: number;
}

/** Diamond slab used by the strata core and the leaf nodes. */
function buildDiamondPlate(
  THREE: typeof THREE_NS,
  width: number,
  height: number,
  material: THREE_NS.Material,
  outline: THREE_NS.Material,
  geometries: THREE_NS.BufferGeometry[],
  materials: THREE_NS.Material[],
  pickables: THREE_NS.Object3D[],
  nodeId: string,
): THREE_NS.Mesh {
  const geo = new THREE.BoxGeometry(width, height, width);
  geo.rotateY(Math.PI / 4);
  const mesh = new THREE.Mesh(geo, material);
  mesh.userData = { nodeId };
  const edges = new THREE.EdgesGeometry(geo, 20);
  mesh.add(new THREE.LineSegments(edges, outline));
  geometries.push(geo, edges);
  materials.push(material, outline);
  pickables.push(mesh);
  return mesh;
}

function buildBoxPart(
  THREE: typeof THREE_NS,
  width: number,
  height: number,
  depth: number,
  x: number,
  y: number,
  z: number,
  material: THREE_NS.Material,
  outline: THREE_NS.Material,
  geometries: THREE_NS.BufferGeometry[],
  pickables: THREE_NS.Object3D[],
  nodeId: string,
): THREE_NS.Mesh {
  const geo = new THREE.BoxGeometry(width, height, depth);
  const mesh = new THREE.Mesh(geo, material);
  mesh.userData = { nodeId };
  mesh.position.set(x, y, z);
  const edges = new THREE.EdgesGeometry(geo, 20);
  mesh.add(new THREE.LineSegments(edges, outline));
  geometries.push(geo, edges);
  pickables.push(mesh);
  return mesh;
}

function buildFlatShapePart(
  THREE: typeof THREE_NS,
  shape: THREE_NS.Shape,
  height: number,
  x: number,
  z: number,
  material: THREE_NS.Material,
  outline: THREE_NS.Material,
  geometries: THREE_NS.BufferGeometry[],
  pickables: THREE_NS.Object3D[],
  nodeId: string,
): THREE_NS.Mesh {
  const geo = new THREE.ExtrudeGeometry(shape, { depth: height, bevelEnabled: false });
  geo.rotateX(-Math.PI / 2);
  geo.translate(0, -height / 2, 0);
  const mesh = new THREE.Mesh(geo, material);
  mesh.userData = { nodeId };
  mesh.position.set(x, 0, z);
  const edges = new THREE.EdgesGeometry(geo, 20);
  mesh.add(new THREE.LineSegments(edges, outline));
  geometries.push(geo, edges);
  pickables.push(mesh);
  return mesh;
}

/**
 * Builds one scene node. A core is the Stategrid mark (pending frame, active
 * chamfered block, done bars, archive bracket), a state node is a hexagonal
 * dock (item cards are added by the canvas), and the remaining kinds are
 * plates of distinct silhouettes.
 */
export function buildNodeEntry(
  THREE: typeof THREE_NS,
  node: SceneNode,
  palette: ScenePalette,
  geometries: THREE_NS.BufferGeometry[],
  materials: THREE_NS.Material[],
  pickables: THREE_NS.Object3D[],
): SceneNodeEntry {
  const group = new THREE.Group();
  group.position.set(node.pos[0], node.pos[1], node.pos[2]);
  group.userData = { nodeId: node.id };
  const s = node.scale ?? 1;

  const kindColor = colorForNode(node, palette);
  const bodyMat = new THREE.MeshStandardMaterial({
    color: palette.surface,
    emissive: kindColor,
    emissiveIntensity: node.kind === 'core' || node.kind === 'state' ? 0.24 : 0.07,
    roughness: palette.isDark ? 0.34 : 0.56,
    metalness: palette.isDark ? 0.38 : 0.12,
    transparent: true,
    opacity: 0.97,
  });
  const edgeMat = new THREE.LineBasicMaterial({
    color: kindColor,
    transparent: true,
    opacity: node.kind === 'core' || node.kind === 'state' ? 0.92 : 0.6,
  });
  materials.push(bodyMat, edgeMat);

  const entry: SceneNodeEntry = {
    id: node.id,
    node,
    kind: node.kind,
    group,
    bodyMat,
    edgeMat,
    accentMats: [],
    baseY: node.pos[1],
  };

  if (node.kind === 'core') {
    // Stategrid brand mark: four backlog states in a 2x2 grid.
    const accentMat = new THREE.MeshStandardMaterial({
      color: palette.accent,
      emissive: palette.accent,
      emissiveIntensity: palette.isDark ? 0.58 : 0.22,
      roughness: 0.22,
      metalness: 0.42,
    });
    materials.push(accentMat);
    entry.accentMats.push(accentMat);

    const innerGroup = new THREE.Group();
    const cell = 0.62 * s;
    const gap = 0.1 * s;
    const offset = (cell + gap) / 2;
    const plateH = 0.12 * s;
    const stroke = 0.1 * s;
    const half = cell / 2;
    const innerHalf = half - stroke;

    // pending/: open frame (top-left).
    const frame = new THREE.Shape();
    frame.moveTo(-half, -half);
    frame.lineTo(half, -half);
    frame.lineTo(half, half);
    frame.lineTo(-half, half);
    frame.closePath();
    const hole = new THREE.Path();
    hole.moveTo(-innerHalf, -innerHalf);
    hole.lineTo(-innerHalf, innerHalf);
    hole.lineTo(innerHalf, innerHalf);
    hole.lineTo(innerHalf, -innerHalf);
    hole.closePath();
    frame.holes.push(hole);
    innerGroup.add(
      buildFlatShapePart(THREE, frame, plateH, -offset, -offset, bodyMat, edgeMat, geometries, pickables, node.id),
    );

    // active/: solid chamfered block (top-right).
    const chamfer = 0.2 * s;
    const activeShape = new THREE.Shape();
    activeShape.moveTo(-half, -half);
    activeShape.lineTo(half - chamfer, -half);
    activeShape.lineTo(half, -half + chamfer);
    activeShape.lineTo(half, half);
    activeShape.lineTo(-half, half);
    activeShape.closePath();
    const activeMesh = buildFlatShapePart(
      THREE,
      activeShape,
      0.16 * s,
      offset,
      -offset,
      accentMat,
      edgeMat,
      geometries,
      pickables,
      node.id,
    );
    innerGroup.add(activeMesh);

    // done/: two settled bars (bottom-left).
    const barDepth = cell * 0.34;
    const barOffset = (barDepth + cell * 0.27) / 2;
    for (const dz of [-barOffset, barOffset]) {
      innerGroup.add(
        buildBoxPart(
          THREE,
          cell,
          plateH,
          barDepth,
          -offset,
          0,
          offset + dz,
          bodyMat,
          edgeMat,
          geometries,
          pickables,
          node.id,
        ),
      );
    }

    // archive/: open corner bracket (bottom-right).
    const bracketT = stroke;
    innerGroup.add(
      buildBoxPart(
        THREE,
        bracketT,
        plateH,
        cell,
        offset + half - bracketT / 2,
        0,
        offset,
        bodyMat,
        edgeMat,
        geometries,
        pickables,
        node.id,
      ),
    );
    innerGroup.add(
      buildBoxPart(
        THREE,
        cell - bracketT,
        plateH,
        bracketT,
        offset - bracketT / 2,
        0,
        offset + half - bracketT / 2,
        bodyMat,
        edgeMat,
        geometries,
        pickables,
        node.id,
      ),
    );

    group.add(innerGroup);
    entry.innerGroup = innerGroup;
    entry.coreMesh = activeMesh;
    return entry;
  }

  if (node.kind === 'state') {
    // Hexagonal dock: the top face is where the item cards stand.
    const dockGeo = new THREE.CylinderGeometry(1.12 * s, 1.24 * s, 0.2 * s, 6);
    const dock = new THREE.Mesh(dockGeo, bodyMat);
    dock.userData = { nodeId: node.id };
    const dockEdges = new THREE.EdgesGeometry(dockGeo, 18);
    dock.add(new THREE.LineSegments(dockEdges, edgeMat));
    group.add(dock);
    pickables.push(dock);
    geometries.push(dockGeo, dockEdges);

    // Thin accent ring around the dock rim.
    const ringGeo = new THREE.TorusGeometry(1.36 * s, 0.022 * s, 6, 48);
    ringGeo.rotateX(Math.PI / 2);
    const ringMat = new THREE.MeshBasicMaterial({
      color: kindColor,
      transparent: true,
      opacity: palette.isDark ? 0.6 : 0.5,
    });
    const ring = new THREE.Mesh(ringGeo, ringMat);
    ring.position.y = -0.02 * s;
    group.add(ring);
    geometries.push(ringGeo);
    materials.push(ringMat);
    return entry;
  }

  if (node.kind === 'resource') {
    const geo = new THREE.CylinderGeometry(0.42 * s, 0.42 * s, 0.3 * s, 8);
    const mesh = new THREE.Mesh(geo, bodyMat);
    mesh.userData = { nodeId: node.id };
    const edges = new THREE.EdgesGeometry(geo, 18);
    mesh.add(new THREE.LineSegments(edges, edgeMat));
    group.add(mesh);
    pickables.push(mesh);
    geometries.push(geo, edges);
    return entry;
  }

  if (node.kind === 'leaf') {
    const mesh = buildDiamondPlate(
      THREE,
      0.86 * s,
      0.26 * s,
      bodyMat,
      edgeMat,
      geometries,
      materials,
      pickables,
      node.id,
    );
    group.add(mesh);
    return entry;
  }

  if (node.kind === 'entry') {
    const geo = new THREE.BoxGeometry(1.02 * s, 0.52 * s, 1.02 * s);
    const mesh = new THREE.Mesh(geo, bodyMat);
    mesh.userData = { nodeId: node.id };
    const edges = new THREE.EdgesGeometry(geo, 20);
    mesh.add(new THREE.LineSegments(edges, edgeMat));
    group.add(mesh);
    pickables.push(mesh);
    geometries.push(geo, edges);
    return entry;
  }

  // module and tool: bevel-free plates with distinct proportions.
  const width = node.kind === 'tool' ? 0.9 * s : 0.94 * s;
  const height = node.kind === 'tool' ? 0.24 * s : 0.32 * s;
  const geo = new THREE.BoxGeometry(width, height, width);
  if (node.kind === 'tool') geo.rotateY(Math.PI / 4);
  const mesh = new THREE.Mesh(geo, bodyMat);
  mesh.userData = { nodeId: node.id };
  const edges = new THREE.EdgesGeometry(geo, 20);
  mesh.add(new THREE.LineSegments(edges, edgeMat));
  group.add(mesh);
  pickables.push(mesh);
  geometries.push(geo, edges);
  return entry;
}

export function setGridAppearance(
  THREE: typeof THREE_NS,
  material: THREE_NS.Material | THREE_NS.Material[],
  opacity: number,
  colorHex: number,
): void {
  const list = Array.isArray(material) ? material : [material];
  for (const m of list) {
    m.transparent = true;
    m.opacity = opacity;
    if ('color' in m && m.color instanceof THREE.Color) m.color.setHex(colorHex);
  }
}

export function disposeSceneResources(geometries: THREE_NS.BufferGeometry[], materials: THREE_NS.Material[]): void {
  for (const g of geometries) g.dispose();
  for (const m of materials) m.dispose();
}
