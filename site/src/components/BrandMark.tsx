/**
 * Single source of truth for the rbg brand mark, Stategrid: the four backlog
 * states in a 2x2 grid. Pending is an open frame, active a solid chamfered
 * block, done two settled bars, and archive an open corner bracket.
 */

export const STATEGRID = {
  pending: { x: 4.9, y: 4.9, width: 8.2, height: 8.2 },
  active: '18,4 25,4 28,7 28,14 18,14',
  done: [
    { x: 4, y: 18.5, width: 10, height: 3.4 },
    { x: 4, y: 24.6, width: 10, height: 3.4 },
  ],
  archive: 'M 27.1 20 L 27.1 27.1 L 20 27.1',
} as const;

type BrandMarkSize = 'sm' | 'md' | 'lg' | 'xl';
type BrandMarkVariant = 'badge' | 'bare' | 'emblem';

export function BrandMark({
  size = 'md',
  variant = 'badge',
  className,
}: {
  size?: BrandMarkSize;
  variant?: BrandMarkVariant;
  className?: string;
}) {
  const classes = ['brand__mark', `brand__mark--${size}`, `brand__mark--${variant}`, className]
    .filter(Boolean)
    .join(' ');

  return (
    <svg className={classes} viewBox="0 0 32 32" fill="none" aria-hidden="true">
      {variant === 'badge' && <rect className="brand__plate" width="32" height="32" fill="var(--surface-raised)" />}
      {variant === 'emblem' && (
        <g className="brand__reticle" stroke="var(--border-control)" strokeWidth="0.65" strokeOpacity="0.65">
          <line x1="16" y1="1" x2="16" y2="3.5" />
          <line x1="16" y1="28.5" x2="16" y2="31" />
          <line x1="1" y1="15.5" x2="3.5" y2="15.5" />
          <line x1="28.5" y1="15.5" x2="31" y2="15.5" />
        </g>
      )}
      <rect
        className="brand__pending"
        x={STATEGRID.pending.x}
        y={STATEGRID.pending.y}
        width={STATEGRID.pending.width}
        height={STATEGRID.pending.height}
        stroke="var(--text-strong)"
        strokeWidth="1.8"
      />
      <polygon className="brand__active" points={STATEGRID.active} fill="var(--accent-solid)" />
      {STATEGRID.done.map((bar) => (
        <rect
          key={bar.y}
          className="brand__done"
          x={bar.x}
          y={bar.y}
          width={bar.width}
          height={bar.height}
          fill="var(--text-strong)"
        />
      ))}
      <path
        className="brand__archive"
        d={STATEGRID.archive}
        fill="none"
        stroke="var(--text-strong)"
        strokeWidth="1.8"
        strokeLinecap="square"
        strokeLinejoin="miter"
      />
    </svg>
  );
}
