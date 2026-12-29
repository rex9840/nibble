# Personality and looks: where we are

## Done

- Four traits (courage, mood, patience, trust), each from -100 to 100, grow from daily actions. Weights are in `internal/pet/personality.go`; they are game design, only their direction follows child development research.
- Repeats count less within one pet day, early life stages weigh more, and time away or focusing never counts against the player.
- Horns on every hatched pet, under any hat.
- No spots on the body: young pets and adults with no clear trait are plain. The egg is plain too, and rocks while it waits.
- A grown pet's colour is its strongest trait and its mark the next one, once a trait reaches 20. These replace the lumen, moss and grump forms; older lumen and moss pets keep a matching look.

## Next

1. Play it: check the new looks on screen (`./install.sh`, then reopen Nibble).
2. Show courage and trust in behaviour, then mood and patience.
3. A wardrobe page to switch accessories.
4. An about page that describes the pet in plain words, with no scores.

## Open

- Vary each mark a little per pet, so no two look the same.
- Whether 20 is reached often enough in real play.
