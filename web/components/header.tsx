import Link from "next/link";

export function Header() {
  return (
    <header className="top">
      <Link href="/" className="logo" aria-label="Rep Your Uni home">
        <img src="/ink/pennant.svg" alt="" />
        rep your uni
      </Link>
      <nav className="nav" aria-label="Main">
        <Link href="/#play">Play</Link>
        <Link href="/#table">The table</Link>
        <Link href="/#rivalries" className="hide-sm">Rivalries</Link>
      </nav>
    </header>
  );
}

export function Footer() {
  return (
    <footer className="footer">
      <span>Rep Your Uni · settle the beef, one quiz at a time</span>
      <span>Ratings change only when two different universities play.</span>
    </footer>
  );
}
