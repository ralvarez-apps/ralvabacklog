/**
 * Single source of truth for the rbg brand mark: three isometric strata stacked
 * vertically, the middle one filled in the accent colour as the active item.
 * The same three-plate geometry is reused by the Three.js core and SVG fallback.
 */

export const STRATA_PLATES: ReadonlyArray<{
  points: string;
  coords: ReadonlyArray<readonly [number, number]>;
  accent: boolean;
}> = [
  {
    points: '16,4 26,8.5 16,13 6,8.5',
    coords: [
      [16, 4],
      [26, 8.5],
      [16, 13],
      [6, 8.5],
    ],
    accent: false,
  },
  {
    points: '16,11 26,15.5 16,20 6,15.5',
    coords: [
      [16, 11],
      [26, 15.5],
      [16, 20],
      [6, 15.5],
    ],
    accent: true,
  },
  {
    points: '16,18 26,22.5 16,27 6,22.5',
    coords: [
      [16, 18],
      [26, 22.5],
      [16, 27],
      [6, 22.5],
    ],
    accent: false,
  },
];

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
      <g className="brand__strata" stroke="var(--text-strong)" strokeWidth="1.7" strokeLinejoin="round">
        {STRATA_PLATES.map((plate, idx) => (
          <polygon
            key={plate.points}
            className={
              plate.accent
                ? `brand__core${variant === 'emblem' ? ' brand__core--emblem' : ''}`
                : `brand__stratum brand__stratum--${idx === 0 ? 'top' : 'bottom'}`
            }
            points={plate.points}
            fill={plate.accent ? 'var(--accent-solid)' : 'var(--surface-raised)'}
            stroke={plate.accent ? 'var(--accent-solid)' : 'var(--text-strong)'}
          />
        ))}
      </g>
    </svg>
  );
}
