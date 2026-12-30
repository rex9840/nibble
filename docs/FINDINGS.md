# Nibble findings

Our conclusions from the reading in [RESEARCH.md](RESEARCH.md) (2026-12-24).
These are design judgements. We have not tested Nibble on anyone.

## The question

Can a desktop pet be worth keeping open while you work, instead of a distraction?

## What we conclude

| Finding | Confidence | Why |
|---|---|---|
| Short breaks help people feel less tired | Moderate | Meta-analysis, 22 samples; small effect, mostly unclear risk of bias |
| Short breaks make people perform better | **Not shown** | Effect not significant, none seen for demanding tasks |
| Interrupting at a natural pause is less frustrating | Moderate | Controlled study, 16 people, desktop tasks |
| A pet tied to self-care can nudge habits | Weak | 20 students, self-report, no control group |
| The same pet can cause guilt and annoyance | Weak, but cheap to prevent | Written accounts from that study |
| A quiet companion can help some people focus | Weak | Short VR task, ADHD participants; some found it distracting |
| Guilt and FOMO messages keep people around | Moderate, for AI chat apps | Experiments; we refuse to use them anyway |

## What we built from it

| Decision | In this version |
|---|---|
| Still and silent during focus | Yes: no strolling, blinking, bubbles or sounds; needs pause |
| Speak at the end of a session, with free snooze | Yes |
| Quiet spell after a break | Yes: no requests for 5 minutes |
| No guilt: no pleading or streaks | Yes |
| Death can be turned off | Yes: `can die` is on by default, and only time with Nibble open counts |
| Reward care clearly | Yes: treat and hearts after a session |
| Count up, not down | Yes |
| Plain-timer mode, pet moods off | Yes, under `options` |

A focus timer also removes the hardest problem: detecting a good moment to interrupt.
You choose the moment when you start the session.

## What we do not know

1. Whether anyone still runs it after two weeks, or six.
2. Whether it gets people to take more breaks than a plain timer.
3. Whether a moving pet during breaks is welcome or annoying.
4. Whether anyone wants harsh mode.

No study we found tests an on-screen pet during real desk work.

## How we would find out

Ask a few users to run it for two weeks, then ask what annoyed them and whether
they still use it. Compare with a plain timer before claiming the pet helps.
Any usage log must be local, and shared only if the user chooses.
