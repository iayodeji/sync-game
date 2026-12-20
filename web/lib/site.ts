// Public settings, baked in at build time.
export const botNumber = (process.env.NEXT_PUBLIC_WA_NUMBER ?? "").replace(/\D/g, "");

export function playLink(): string {
  return botNumber ? `https://wa.me/${botNumber}?text=play` : "#how-it-works";
}

export type DeckCard = { id: string; name: string; tag: string; sample: string; art: string; alt: string };

// Mirrors the decks in the API (api/internal/game/decks.go) for the landing page.
export const decks: DeckCard[] = [
  { id: "first-meet", name: "First Meet", tag: "Icebreaker", sample: "What instantly makes your day better?", art: "cups", alt: "Two mugs clinking" },
  { id: "naija-life", name: "Naija Life", tag: "Local", sample: "Party jollof or home jollof?", art: "jollof", alt: "A pot of jollof rice" },
  { id: "throwback", name: "Throwback", tag: "Nostalgia", sample: "At school you were…", art: "cassette", alt: "A cassette tape" },
  { id: "hot-takes", name: "Hot Takes", tag: "Debate", sample: "Is 'on my way' from home a lie?", art: "chili", alt: "A chili pepper" },
  { id: "would-you-rather", name: "Would You Rather", tag: "Quick", sample: "Free flights or free food for life?", art: "signpost", alt: "A signpost pointing two ways" },
  { id: "deep-end", name: "Deep End", tag: "Real talk", sample: "You feel most loved through…", art: "iceberg", alt: "An iceberg, mostly under water" },
  { id: "us-two", name: "Us Two", tag: "Couples", sample: "Who said 'I like you' first?", art: "heart", alt: "A heart" },
  { id: "squad", name: "Squad", tag: "Friends", sample: "Who replies last in the group?", art: "squad", alt: "Three speech bubbles" },
  { id: "christmas", name: "Christmas Special", tag: "Seasonal", sample: "Which Christmas food would you fight for?", art: "tree", alt: "A Christmas tree" },
];
