import Link from "next/link";

export function Logo() {
  return (
    <Link href="/" className="logo" aria-label="Sync home">
      <svg width="30" height="30" viewBox="0 0 34 34" fill="none" aria-hidden="true">
        <rect x="2" y="5" width="20" height="16" rx="6" stroke="#C23A1A" strokeWidth="3" />
        <rect x="12" y="13" width="20" height="16" rx="6" stroke="#16140F" strokeWidth="3" />
      </svg>
      sync
    </Link>
  );
}
