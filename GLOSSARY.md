# PredictBall

A sports-prediction app: users follow **Competitions**, predict match outcomes, and earn points under each **Sport**'s **Scoring System**.

## Language

**Sport**:
A discipline PredictBall hosts predictions for (football, basketball; tennis and counter-strike are planned). Each **Sport** has its own match format, **Scoring System**, and prediction rules.
_Avoid_: game, mode, category

**Competition**:
A league or tournament within a single **Sport** (e.g. NBA, Premier League) that users follow and predict on. Identified by a competition ID.
_Avoid_: league (when meaning any competition), tournament (when meaning any competition)

**Subspace**:
The part of the app dedicated to one **Sport**, holding that sport's competition, schedule, league and prediction pages.
_Avoid_: section, tab, module

**Unified Home**:
The single app-wide home page that aggregates competitions from every **Sport** in one feed.
_Avoid_: dashboard, feed, main page

**Scoring System**:
The points rules of a **Sport**: how a predicted result is converted into points. Defined per **Sport**, not globally.
_Avoid_: scoring, point system

**Power-ups**:
Optional per-matchday rule boosters a **Sport** may support (football has them; basketball does not). A **Sport** either supports power-ups or declares it does not.
_Avoid_: boosts, bonuses
