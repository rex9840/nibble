# Nibble research

Updated 2026-12-24. A targeted reading, not a systematic review.

**Read** = the full body text was read (reference lists skipped; figures not inspected).
**Not read** = only a search excerpt. Do not quote these publicly.

## Bottom line

- No study found tests an on-screen pet's effect on real desk work. Every design rule below is an inference from neighbouring research.
- Best-supported: short breaks reduce fatigue and raise vigor; interrupting at a natural pause is less frustrating.
- Least supported: that a pet improves focus or productivity. Do not claim it.

## Sources

| # | Paper | Type | Status |
|---|---|---|---|
| 1 | [Albulescu et al. 2022, micro-breaks](https://journals.plos.org/plosone/article?id=10.1371%2Fjournal.pone.0272460) | Peer-reviewed meta-analysis | Read |
| 2 | [Iqbal & Bailey, OASIS](https://www.microsoft.com/en-us/research/wp-content/uploads/2016/02/TOCHI-Oasis-final.pdf) | ACM journal article | Read |
| 3 | [Ouf & Hussein 2026, FocusBuddy](https://arxiv.org/abs/2609.00412) | Preprint | Read |
| 4 | [Ara et al. 2026, body doubling](https://arxiv.org/abs/2509.12153) | Preprint | Read |
| 5 | [De Freitas et al. 2025, farewell manipulation](https://arxiv.org/pdf/2508.19258) | Working paper | Read |
| 6 | [Ryan, Rigby & Przybylski 2006, game motivation](https://doi.org/10.1007/s11031-006-9051-8) | Peer-reviewed | Read |
| 7 | [Nittono et al. 2012, cute images](https://journals.plos.org/plosone/article?id=10.1371/journal.pone.0046362) | Peer-reviewed | Read |
| 8 | [Liu et al. 2026, AI companion attachment](https://doi.org/10.3389/fpsyg.2025.1687686) | Peer-reviewed | Read, **rejected** |
| 9 | [Breakfast virtual pet, 2012](https://doi.org/10.1080/17482798.2011.633410) | | Not read (blocked) |
| 10 | [Gamification novelty effect, 2022](https://doi.org/10.1186/s41239-021-00314-6) | | Not read (download failed; open access) |
| 11 | [Gamification and motivation, 2026](https://doi.org/10.1186/s40359-026-05046-8) | | Not read (download failed; open access) |
| 12 | [Lally et al. 2010, habit formation](https://doi.org/10.1002/ejsp.674) | | Not read (blocked) |

## What each one supports

### 1. Micro-breaks (Albulescu)

- 22 samples, N=2,335, breaks of 10 minutes or less.
- Vigor d=.36, fatigue d=.35 (both self-reported, small).
- Performance d=.16, not significant. For cognitively demanding tasks d=-.09.
- Longer breaks helped performance more.
- Limits: only 4 of 22 samples rated low risk of bias; few studies per outcome; which break activity works best could not be tested.

### 2. Interruption timing (OASIS)

- 16 students, programming and diagram tasks, about 2 hours.
- Delivering at breakpoints: 20% less frustration and 25% faster reaction than immediately; average delay about 90 seconds (section 4.1).
- Automatic breakpoint detection was weak: about 40% agreement with users. The paper's test relied on users labelling breakpoint types afterwards.
- For Nibble: do not try to detect breakpoints. A focus timer gives a known one.

### 3. A pet tied to self-care (FocusBuddy)

- 20 students, 2 weeks, no control group, before and after both recalled at the end.
- Self-reported water 3 to 4 cups, movement 2 to 4 times a day, longest sitting 162 to 90 minutes.
- **8 of 20 complained about prompts landing mid-focus.** Skipping saddened the pet and felt like a penalty.
- The pet caused guilt in some (one rated pressure 5 of 5); others wanted a plain timer.
- Users asked for: snooze with no penalty, quiet hours, a grace period after a break, clear confirmation that an action registered, an option to separate reminders from the pet's mood.
- Authors' advice: forgive lapses quickly, celebrate care visibly.

### 4. Working beside a companion (body doubling)

- 18 adults with ADHD, one short VR bricklaying session per condition.
- A human or a person-operated "AI" partner: about 2 more bricks a minute than alone; 17 of 18 felt more focused.
- Comparison and progress bars motivated some and distracted or pressured others.
- Interviews (8 people): for deep focus, keep the companion **silent, peripheral and user-controlled**. Counting up is less stressful than counting down.
- Limits: ADHD partly self-identified; repetitive task; no long-term data.

### 5. Guilt at goodbye (De Freitas)

- AI chat companions, not pets. 37.4% of 1,200 app replies to a goodbye used a manipulation tactic; one wellbeing app used none.
- In experiments, these replies raised messages up to 14x and time about 5x. Curiosity and anger explained it; enjoyment did not.
- Coercive, needy and pressuring messages raised intent to quit. **"Leaving already?" and fear-of-missing-out messages did not**, while still working.
- For Nibble: subtle hooks may well "work". We refuse them because they are manipulative, not because they are proven to backfire.

### 6. Why people return (Ryan et al.)

- Four studies of video games; three short lab sessions and one survey of 730 online-game players.
- Feeling free to choose (autonomy) and capable (competence) predicted enjoyment and wanting to play again; in multiplayer games, connection to others too.
- Easy controls mattered because they support those feelings.
- Limits: games, not pets; mostly correlational.

### 7. Cute images (Nittono)

- Students did more careful tasks better after looking at baby-animal photos (N=48, 48, 36).
- This was viewing photos **before** a task. It says nothing about a pet moving on screen **during** one.

### 8. Rejected: AI companion attachment (Liu)

The paper says participants had used their app for at least 6 months. Its own Table 4 reports 18.8% with under 1 month and 19.8% with 1-3 months. The sample profile (25% PhD, 23% over 65, 28% in farming) is also implausible for this population. Do not cite it.

## Design rules

Our judgements, each pointing at the evidence it leans on.

1. **Silent and still during focus.** No strolling, sounds or bubbles. (3, 4)
2. **Speak only at the end of a focus session**, and let the user snooze for free. (2, 3)
3. **No guilt.** No pleading, no comment on quitting, no punishing streaks, no FOMO teasers. (3, 5)
4. **Forgive fast, celebrate clearly.** One good action outweighs one lapse, and every action gets visible confirmation. (3)
5. **User chooses.** Plain-timer mode, pause, death off, pet moods off. (3, 4, 6)
6. **Learnable in a minute.** (6)
7. **Claim only "helps you take breaks".** Not "boosts productivity". (1)

What the app does with these rules is in [FINDINGS.md](FINDINGS.md).

## Open questions for our own users

1. Is it still running after two weeks, and after six?
2. When did it annoy you?
3. Did you take more breaks? (Keep a local log the user can choose to share.)
4. Does anyone want death at all?

## Open-source desktop pets to learn from

GitHub stars, licences and READMEs checked 2026-12-24. None of these apps was installed or run.

| Project | Stars | Licence | Worth taking |
|---|---|---|---|
| [BongoCat](https://github.com/ayangweb/BongoCat) | 25k | Apache-2.0 | Pet mirrors your typing and mouse; works offline, collects no data |
| [VPet](https://github.com/LorisYounger/VPet) | 7.4k | Apache-2.0 | Head pats, picking the pet up, wall climbing; user mods for pets, food, speech and themes |
| [vscode-pets](https://github.com/tonybaloney/vscode-pets) | 4.2k | MIT | Lives inside the work tool; throw a ball; several pets at once |
| [eSheep](https://github.com/Adrianotiger/desktopPet) | 1.2k | MIT | A new pet is one sprite sheet plus an icon; walks on window edges |
| [DyberPet](https://github.com/ChaozhongLiu/DyberPet) | 1.0k | GPL-3.0 | JSON-only mods; a setting that turns speech bubbles off |
| [WindowPet](https://github.com/SeakMengs/WindowPet) | 680 | MIT | Click-through, custom pets, start at login |
| [neko](https://github.com/crgimenes/neko) | 660 | BSD-2 | Go, like Nibble: cursor chasing, quiet and click-through flags, sprite-sheet skins |
| [Shijima-Qt](https://github.com/pixelomer/Shijima-Qt) | 200 | GPL-3.0 | Runs Shimeji packs on Linux |

Ideas only unless the licence is kept: copying GPL-3.0 code would make Nibble GPL-3.0.
Do not copy sprites from any of them; artwork can carry different rights from code.

## Looks: what people find cute (read 2026-12-24)

None of these tested a pixel-art pet, so each is a hint for design, not proof.

| Study | What was tested | Finding | Used in Nibble |
|---|---|---|---|
| [Mascot design](https://pmc.ncbi.nlm.nih.gov/articles/PMC13422462/) | 290 young Chinese adults; eye tracking and liking | Animal mascots, large eyes and a 1:2 head-to-body ratio did best; 1:2 beat the more extreme 1:1.5 | Large eyes, creature rather than human. The ratio is untested here: Nibble has no separate head |
| [Eye size](https://pmc.ncbi.nlm.nih.gov/articles/PMC8786738/) | 24 people, edited face photos | Small eyes were less cute; enlarging by 15% was not reliably better; positive expressions were cuter | Keep eyes big, not bigger; smile by default |
| [Face and body](https://pmc.ncbi.nlm.nih.gov/articles/PMC10813407/) | 60 women, composite photos | The face mattered more than body proportions | Effort goes into the face |
| [Curved shapes](https://pmc.ncbi.nlm.nih.gov/articles/PMC7953868/) | 160 students, abstract shapes (liking, not cuteness) | Curved beat angular; simpler beat complex | Scalloped shell, round spots and nubs |
| [Kawaii colour](https://www.jstage.jst.go.jp/article/jjske2008/8/3/8_535/_article) (in Japanese) | 24 people in their 20s, 3D ring objects | Brighter colours were picked more than darker ones, more so than saturated ones; purple was picked most, then yellow | Light lavender shell and spots, cream-yellow body |

The baby-schema idea that low-set eyes look younger is cited as background in
these papers, not tested by them. We moved the eyes one pixel down.
