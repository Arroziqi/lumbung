// Lumbung mark — mirror of design/brand/lumbung-mark.svg.
export function LogoMark({ size = 32 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
      <rect width="64" height="64" rx="16" fill="#047860" />
      <path fill="#fff" d="M32 9C23.5 15.5 17.2 25.6 15.6 37.5a1.5 1.5 0 0 0 1.5 1.7h29.8a1.5 1.5 0 0 0 1.5-1.7C46.8 25.6 40.5 15.5 32 9Z" />
      <ellipse cx="32" cy="28" rx="3.2" ry="5" fill="#047860" />
      <rect x="20" y="40.5" width="24" height="6" rx="1.5" fill="#fff" />
      <rect x="22.5" y="46.5" width="3.5" height="8.5" rx="1.2" fill="#fff" />
      <rect x="38" y="46.5" width="3.5" height="8.5" rx="1.2" fill="#fff" />
    </svg>
  );
}
