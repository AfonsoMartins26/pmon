"use client";

import { useMemo, useRef } from "react";
import { Canvas, useFrame } from "@react-three/fiber";
import * as THREE from "three";

const ACCENT = new THREE.Color("#4FD1C5");
const BASE = new THREE.Color("#2A3138");

/** One bar per process on an imaginary machine, ranked by load. */
function Bars({ cols, rows }: { cols: number; rows: number }) {
  const count = cols * rows;
  const mesh = useRef<THREE.InstancedMesh>(null);
  const dummy = useMemo(() => new THREE.Object3D(), []);

  const items = useMemo(() => {
    const list = Array.from({ length: count }, () => {
      const heavy = Math.random() < 0.1;
      return {
        cpu: heavy ? 0.4 + Math.random() * 0.6 : Math.random() * Math.random() * 0.2,
        phase: Math.random() * Math.PI * 2,
        h: 0.02,
        rank: 0,
      };
    });
    [...list]
      .sort((a, b) => b.cpu - a.cpu)
      .forEach((it, rank) => { it.rank = rank; });
    return list;
  }, [count]);

  const spacing = cols < 20 ? 2.3 : 1.6;

  useFrame((state, delta) => {
    const m = mesh.current;
    if (!m) return;
    const dt = Math.min(delta, 0.05);
    const t = state.clock.elapsedTime;

    for (let i = 0; i < count; i++) {
      const it = items[i];
      const col = it.rank % cols;
      const row = Math.floor(it.rank / cols);
      const target = 0.06 + it.cpu * 5.4 * (0.85 + 0.15 * Math.sin(t * 0.9 + it.phase));
      it.h += (target - it.h) * (1 - Math.pow(0.002, dt));

      dummy.position.set(
        (col - (cols - 1) / 2) * spacing,
        it.h / 2,
        (row - (rows - 1) / 2) * spacing
      );
      dummy.scale.set(0.42, Math.max(it.h, 0.02), 0.42);
      dummy.updateMatrix();
      m.setMatrixAt(i, dummy.matrix);
      m.setColorAt(i, it.cpu > 0.65 ? ACCENT : BASE);
    }
    m.instanceMatrix.needsUpdate = true;
    if (m.instanceColor) m.instanceColor.needsUpdate = true;

    const ang = -0.35 + Math.sin(t * 0.06) * 0.16;
    state.camera.position.set(Math.sin(ang) * 24, 8.5, Math.cos(ang) * 24);
    state.camera.lookAt(0, 1.6, 0);
  });

  return (
    <instancedMesh ref={mesh} args={[undefined, undefined, count]} frustumCulled={false}>
      <boxGeometry args={[1, 1, 1]} />
      <meshBasicMaterial transparent opacity={0.5} depthWrite={false} />
    </instancedMesh>
  );
}

/** Ambient depth behind the hero. Decorative, and it says so. */
export default function Field() {
  const small = typeof window !== "undefined" && window.innerWidth < 620;
  return (
    <div id="field" aria-hidden="true">
      <Canvas
        camera={{ fov: 40, position: [0, 8.5, 24] }}
        dpr={[1, small ? 1.2 : 1.6]}
        gl={{ antialias: !small, alpha: true, powerPreference: "low-power" }}
        frameloop="always"
      >
        <Bars cols={small ? 16 : 30} rows={small ? 7 : 11} />
      </Canvas>
    </div>
  );
}
