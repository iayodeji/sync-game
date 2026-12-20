package game

// Deck is a themed set of questions. Every question has exactly three
// options so it fits WhatsApp reply buttons (max 3, 20 characters each).
type Deck struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	Tag       string     `json:"tag"`
	Blurb     string     `json:"blurb"`
	Questions []Question `json:"-"`
}

type Question struct {
	Text    string    `json:"text"`
	Options [3]string `json:"options"`
}

func q(text, a, b, c string) Question { return Question{Text: text, Options: [3]string{a, b, c}} }

var decks = []Deck{
	{ID: "first-meet", Name: "First Meet", Tag: "Icebreaker", Blurb: "Easy questions for someone you just met.", Questions: []Question{
		q("What instantly makes your day better?", "Good food", "A kind message", "Extra sleep"),
		q("Perfect Saturday?", "Out with people", "Home, no plans", "Somewhere new"),
		q("Your phone battery is at…", "Always 80%+", "Living on 12%", "Charger in hand"),
		q("Pick a superpower", "Teleport", "Read minds", "Pause time"),
		q("Morning person?", "Up with the sun", "Don't talk to me", "Depends on coffee"),
		q("Group chats: you are the…", "Meme sender", "Silent reader", "Voice-note person"),
		q("Best way to unwind?", "Music", "A long walk", "Series binge"),
		q("Dream trip?", "Beach", "Big city", "Mountains"),
		q("How do you text?", "Long paragraphs", "One word", "All emojis"),
		q("Pick a snack", "Something sweet", "Something salty", "Fruit, honestly"),
	}},
	{ID: "naija-life", Name: "Naija Life", Tag: "Local", Blurb: "Jollof wars and everything in between.", Questions: []Question{
		q("Party jollof or home jollof?", "Party jollof", "Home jollof", "Both, obviously"),
		q("Agege bread with…", "Butter", "Akara", "Nothing, plain"),
		q("Best swallow?", "Pounded yam", "Amala", "Eba"),
		q("When NEPA takes light you…", "Sleep early", "Gen goes on", "Go out"),
		q("Danfo or keke?", "Danfo", "Keke", "I'm walking"),
		q("Owambe priority?", "The food", "The aso ebi", "The dancing"),
		q("Suya: how spicy?", "Extra yaji", "Normal", "No pepper please"),
		q("Best Naija snack?", "Puff-puff", "Chin chin", "Plantain chips"),
		q("Weekend in Lagos?", "Beach", "Owambe", "Home, traffic no"),
		q("Indomie style?", "With egg", "With sausage", "Plain is fine"),
	}},
	{ID: "throwback", Name: "Throwback", Tag: "Nostalgia", Blurb: "Childhood, school days and old favourites.", Questions: []Question{
		q("Best part of school?", "Break time", "Friends", "Going home"),
		q("Childhood dream job?", "Doctor", "Footballer", "Musician"),
		q("Favourite cartoon era?", "Tom & Jerry", "Power Rangers", "Ben 10"),
		q("At school you were…", "Class captain", "Class clown", "Quietly brilliant"),
		q("Best childhood treat?", "Ice cream", "Sweets", "Biscuits"),
		q("Weekend as a kid?", "Cartoons all day", "Outside playing", "Chores, sadly"),
		q("You got punished for…", "Talking too much", "Coming home late", "Never, saint"),
		q("First phone vibe?", "Snake game", "Ringtones", "Didn't have one"),
	}},
	{ID: "hot-takes", Name: "Hot Takes", Tag: "Debate", Blurb: "Pick a side and defend it.", Questions: []Question{
		q("Is 'on my way' from home a lie?", "Yes, a lie", "No, it's a plan", "It's a vibe"),
		q("Pineapple on pizza?", "Love it", "Crime", "Never tried"),
		q("Voice notes?", "Best invention", "Just text me", "Only short ones"),
		q("Read receipts on or off?", "On", "Off", "Depends who"),
		q("Is cereal a soup?", "Yes", "No", "Stop this"),
		q("Splitting the bill on a date?", "Always split", "Asker pays", "Depends"),
		q("Late by 15 minutes is…", "On time", "Rude", "Early for me"),
		q("Movies at home or cinema?", "Cinema", "Home", "Phone in bed"),
	}},
	{ID: "would-you-rather", Name: "Would You Rather", Tag: "Quick", Blurb: "Fast choices, no overthinking.", Questions: []Question{
		q("Free flights or free food for life?", "Free flights", "Free food", "Can't choose"),
		q("Rather be…", "Famous", "Rich, unknown", "Neither"),
		q("No music or no movies?", "No music", "No movies", "Too painful"),
		q("Live by the beach or the city?", "Beach", "City", "Countryside"),
		q("Rather speak every language or play every instrument?", "Every language", "Every instrument", "Both, greedy"),
		q("Always 10 min late or 20 min early?", "10 late", "20 early", "Exactly on time"),
		q("Give up your phone or your bed for a month?", "Phone", "Bed", "Neither, sorry"),
		q("Rather time travel to…", "The past", "The future", "Stay here"),
	}},
	{ID: "deep-end", Name: "Deep End", Tag: "Real talk", Blurb: "For when you want to know someone properly.", Questions: []Question{
		q("What matters most in a friend?", "Loyalty", "Honesty", "Fun"),
		q("When stressed you…", "Talk it out", "Go quiet", "Keep busy"),
		q("Success to you means…", "Freedom", "Family", "Impact"),
		q("You feel most loved through…", "Words", "Time together", "Thoughtful gifts"),
		q("Biggest fear?", "Failing", "Being alone", "Wasting time"),
		q("Do you forgive easily?", "Yes", "Takes a while", "I remember"),
		q("Best decision you made was about…", "Work or school", "People", "Myself"),
		q("Where will you be in 5 years?", "Same city", "Another country", "No idea"),
	}},
	{ID: "us-two", Name: "Us Two", Tag: "Couples", Blurb: "For partners and crushes.", Questions: []Question{
		q("Who said 'I like you' first?", "Me", "You", "Still unclear"),
		q("Perfect date night?", "Dinner out", "Movie at home", "Something new"),
		q("Who apologises first?", "Me", "You", "Whoever's wrong"),
		q("Who is the better cook?", "Me", "You", "We order in"),
		q("Love language?", "Words", "Touch", "Acts of service"),
		q("Who is more jealous?", "Me", "You", "Neither, mature"),
		q("Favourite time together?", "Long calls", "Quiet days", "Going out"),
		q("Who plans the dates?", "Me", "You", "Nobody, oops"),
	}},
	{ID: "squad", Name: "Squad", Tag: "Friends", Blurb: "Best friends, work friends, the group chat.", Questions: []Question{
		q("Who replies last in the group?", "Me", "You", "Someone else"),
		q("Who is always late?", "Me", "You", "We both are"),
		q("Best squad activity?", "Food spot", "Game night", "Just gisting"),
		q("Who gives the best advice?", "Me", "You", "Google"),
		q("Who would survive a zombie movie?", "Me", "You", "Neither of us"),
		q("Who started this friendship?", "Me", "You", "Fate"),
		q("Who keeps secrets better?", "Me", "You", "Nobody, honestly"),
		q("Next trip together?", "Beach", "City break", "Road trip"),
	}},
	{ID: "christmas", Name: "Christmas Special", Tag: "Seasonal", Blurb: "Food, family and December chaos.", Questions: []Question{
		q("Which Christmas food would you fight for?", "Jollof", "Chicken", "Small chops"),
		q("Christmas day plan?", "Family house", "Church and chill", "Party"),
		q("Best part of December?", "Food", "Time off", "The vibes"),
		q("Gift style?", "Thoughtful", "Practical", "Cash, honestly"),
		q("Christmas outfit?", "New clothes", "Matching family", "Pyjamas"),
		q("Carols or Afrobeats?", "Carols", "Afrobeats", "Both, loud"),
		q("Who decorates?", "Me", "You", "Nobody"),
		q("New Year resolution?", "Fitness", "Money", "Don't do them"),
	}},
}

// Decks returns the playable decks in menu order.
func Decks() []Deck { return decks }

// DeckByID finds a deck. "shuffle" returns a mixed deck built from all others.
func DeckByID(id string) (Deck, bool) {
	if id == "shuffle" {
		return shuffleDeck(), true
	}
	for _, d := range decks {
		if d.ID == id {
			return d, true
		}
	}
	return Deck{}, false
}

func shuffleDeck() Deck {
	d := Deck{ID: "shuffle", Name: "Shuffle", Tag: "Mixed", Blurb: "A bit of every deck."}
	for _, x := range decks {
		if x.ID == "us-two" { // couple questions assume a relationship
			continue
		}
		d.Questions = append(d.Questions, x.Questions...)
	}
	return d
}
