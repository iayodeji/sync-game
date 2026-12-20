import { Logo } from "./logo";
import { decks, playLink } from "@/lib/site";

export default function Home() {
  const play = playLink();
  return (
    <div className="wrap">
      <header className="top">
        <Logo />
        <a className="btn btn-red" href={play}>Play on WhatsApp</a>
      </header>

      <main>
        <section className="hero">
          <div>
            <span className="kicker">A two-player game on WhatsApp</span>
            <h1 style={{ marginTop: 12 }}>How well do you actually know them?</h1>
            <p>
              Pick a deck, send a link to anyone. The same question lands on both phones: answer for yourself, then
              guess what they said. Every third round is a Snap round, and the fastest thumb wins.
            </p>
            <div className="actions">
              <a className="btn btn-red" href={play}>Start a game</a>
              <a className="btn btn-line" href="#decks">See the decks</a>
            </div>
          </div>
          <div className="hero-art" aria-hidden="true">
            <img className="web" src="/ink/web.svg" alt="" />
            <img className="heart" src="/ink/heart.svg" alt="" />
            <img className="spider" src="/ink/spider.svg" alt="" />
          </div>
        </section>

        <section className="section" id="how-it-works">
          <span className="kicker">How it works</span>
          <h2>Three steps, no app to install</h2>
          <div className="steps">
            <div className="card step">
              <img src="/ink/phone.svg" alt="" />
              <span className="kicker">01 · Start</span>
              <h3>Text “play” to Sync</h3>
              <p>Pick a deck and Sync gives you a join link. Forward it to a partner, a new friend, your sibling.</p>
            </div>
            <div className="card step">
              <img src="/ink/thought.svg" alt="" />
              <span className="kicker">02 · Read me</span>
              <h3>Answer, then guess</h3>
              <p>Tap your answer, then guess theirs. A right guess is +2. If you both picked the same thing, +1 each.</p>
            </div>
            <div className="card step red">
              <img src="/ink/stopwatch.svg" alt="" />
              <span className="kicker">03 · Snap</span>
              <h3>Wait for it… GO</h3>
              <p>Every third round. First reply after GO wins +3. Reply too early and it&apos;s a false start.</p>
            </div>
          </div>
        </section>

        <section className="section" id="decks">
          <span className="kicker">Decks</span>
          <h2>Pick a vibe. Every deck plays the same way.</h2>
          <div className="decks">
            {decks.map((d) => (
              <div className="card deck" key={d.id}>
                <div className="row">
                  <h3>{d.name}</h3>
                  <span className="tag">{d.tag}</span>
                </div>
                <p>“{d.sample}”</p>
                <img src={`/ink/${d.art}.svg`} alt={d.alt} />
              </div>
            ))}
          </div>
        </section>
      </main>

      <footer className="footer">
        <span>Sync · a little game about knowing each other</span>
        <span>Your number is only used to run the game and is never shown on the site.</span>
      </footer>
    </div>
  );
}
