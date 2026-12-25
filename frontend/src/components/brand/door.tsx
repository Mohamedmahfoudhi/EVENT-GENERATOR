/** A studded door of Sidi Bou Said, drawn with the studs that give these doors their patterns. */

type Point = [x: number, y: number];

const round = (n: number) => Math.round(n * 10) / 10;

function line(from: Point, to: Point, step = 11): Point[] {
  const n = Math.max(1, Math.round(Math.hypot(to[0] - from[0], to[1] - from[1]) / step));
  return Array.from({ length: n + 1 }, (_, i) => [
    from[0] + ((to[0] - from[0]) * i) / n,
    from[1] + ((to[1] - from[1]) * i) / n,
  ]);
}

function arc(cx: number, cy: number, r: number, start: number, end: number, step = 11): Point[] {
  const n = Math.max(1, Math.round((r * Math.abs(end - start)) / step));
  return Array.from({ length: n + 1 }, (_, i) => {
    const a = start + ((end - start) * i) / n;
    return [cx + r * Math.cos(a), cy + r * Math.sin(a)];
  });
}

function star(cx: number, cy: number, r: number): Point[] {
  const corners = Array.from({ length: 16 }, (_, i): Point => {
    const a = (i * Math.PI) / 8;
    const radius = i % 2 ? r * 0.72 : r;
    return [cx + radius * Math.cos(a), cy + radius * Math.sin(a)];
  });
  return corners.flatMap((corner, i) => line(corner, corners[(i + 1) % 16], 10).slice(1));
}

// Right leaf, mirrored for the left one. The door is 320 wide, centered on x = 0.
const leaf: Point[] = [
  ...line([9, 40], [9, 520], 12),
  ...arc(0, 180, 138, -Math.PI / 2 + 0.07, 0, 12),
  ...line([138, 192], [138, 520], 12),
  ...arc(0, 180, 104, -Math.PI / 2 + 0.09, 0, 12),
  ...line([104, 180], [9, 180], 12).slice(0, -1),
  ...star(73, 262, 44),
  ...star(73, 262, 18),
  ...line([28, 330], [118, 330], 11),
  ...line([28, 330], [73, 385], 11).slice(1),
  ...line([118, 330], [73, 385], 11).slice(1, -1),
  ...line([28, 440], [73, 385], 11).slice(0, -1),
  ...line([118, 440], [73, 385], 11).slice(0, -1),
  ...line([28, 440], [118, 440], 11).slice(1, -1),
  ...line([28, 478], [118, 478], 11),
  ...line([28, 500], [118, 500], 11),
];

const studs = [...leaf, ...leaf.map(([x, y]): Point => [-x, y])]
  .map(([x, y]) => `M${round(x)} ${round(y)}h.01`)
  .join("");

export function Door({ className }: { className?: string }) {
  return (
    <svg viewBox="-200 0 400 536" className={className} aria-hidden="true" preserveAspectRatio="xMidYMax meet">
      <path d="M-190 536V190a190 190 0 0 1 380 0v346z" className="fill-white stroke-line" strokeWidth="2" />
      <path d="M-160 536V180a160 160 0 0 1 320 0v356z" className="fill-door" />
      <path d="M0 20V536" className="stroke-door-deep" strokeWidth="3" />
      <path d={studs} className="stroke-ink" strokeWidth="5.4" strokeLinecap="round" />
      <g className="fill-none stroke-glaze" strokeWidth="5">
        <circle cx="-26" cy="352" r="11" />
        <circle cx="26" cy="352" r="11" />
      </g>
    </svg>
  );
}
