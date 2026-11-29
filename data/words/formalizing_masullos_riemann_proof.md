# On formalizing *The Music of the Primes*

2026-11-28

*The views and opinions expressed in this post are
strictly my own: They do not reflect any official
policy, position, or endoresement of my employer.*

## Motivations

I have long been fascinated by prime numbers (see
my homepage's list of things I particularly enjoy).
It started around 15 years ago when I saw that the
sum of all natural numbers is $-\frac{1}{12}$.

This clickbait fact led me to YouTube which eventually
introduced me to the [Riemann Zeta Function](https://en.wikipedia.org/wiki/Riemann_zeta_function):

$$
\zeta(s) = 1 + 
\frac{1}{2^s} +
\frac{1}{3^s} +
\frac{1}{4^s} +
\frac{1}{5^s} +
\cdots \qquad (\Re(s) > 1)
$$

Now, I called it "clickbait" because it is not
the traditional infinte sum you imagine, it is
merely evaluating:

$$
\zeta(-1) = -\frac{1}{12}
$$

Regardless, I found this deeply interesting and
always found myself re-visiting this topic. When
the news of [Levent Alpöge's proof](https://alpo.ge/remark.pdf)
circulated on Friday, November 20, 2026, I was
both elated and sad that, this too, was collateral
damage in the saga of frontier labs strip mining
mathematics.

However, hours later, news of Alessandro Masullo’s
940-page manuscript
[*The Music of the Primes*](https://math216.wordpress.com/2026/11/20/hurried-announcement-alessandro-masullo-grh)
reached me. **I could not believe it.**

## Background

I am not a mathematician. I am simply a human
who likes programming and prime numbers way too
much. For a coherent introduction into this topic,
I find that 3Blue1Brown's [*But what is the Riemann hypothesis? Visualizing the zeta function*](https://www.youtube.com/watch?v=sD0NjbwqlYw) is a lovely starting
point.

For months, I have been experimenting with LLMs
and their abstractions in curating and reviewing
a [personal proofs repository](https://github.com/thatnealpatel/proofs).
I push results as they develop. When I have the
time, I write them up and post them under the
[**Proofs** heading on my homepage](/).

My interest in maths has led me down of a path
of experimenting and writing many different types
of programs: For example, I grew frustrated with
how Claude Code operates for research work, so
I started prototyping my own harness. I used this
prototype interactively to review a
[proof](https://research.swtch.com/fp-proof)
and its
[implementation](https://go-review.googlesource.com/c/go/+/743860/2..5?tab=comments)
for faster unrounded floating-point scaling in Go 1.27.

After seeing the utility, I went all-in. I
maintain a bespoke research-first harness
that I have daily driven since August 2026.

Additionally, I recently published an experimental
abstraction that I believe is what is next beyond
the agentic coding harness: [`patel.codes/godel`](https://pkg.go.dev/patel.codes/godel),
which is named after one of my favorite mathematicians.

When I saw Masullo's announcement, I wanted to
back the "little guy" so-to-speak. I'm never
going to solve this problem, but I figured I could
perhaps help accelerate the acceptance of a the
human-authored solution.

It was significantly more comprehensible, and at
the time, there was significant doubt of the timeline
to refactor the ~17 million lines of Lean code that
Alpöge published.[^1]

## Divergence

The words of Terence Tao at [ICM 2026](https://teorth.github.io/tao-web/slides/age-of-ai-icm-2026.pdf)
really stuck with me. I did not want to just keep
poking a machine and generating proofs without a
commitment to making the material and impact more
understandable. After months of experimenting with
tooling aligned with this philosophy, creating and
understanding proofs I generate, and submitting a
subset of them to OEIS to close open conjectures[^2],
I have hundreds of other proofs that simply sit in
my backlog because I haven't the time to properly
get to them.

With this in hand, I felt that Masullo's manuscript
was the next challenge. Using `patel.codes/godel`,
I created [`thatnealpatel/grh`](https://github.com/thatnealpatel/grh).
I used my intuition that I had been building for
months to seed a workflow that could attack the
formalization task at scale.

For those unfamiliar, there is a difference in using
agents to **develop new maths** versus **formalize
existing maths.** The former is significantly harder
and (at least as of writing) has shown to still require
some human expert attention. The latter, while
usually routine, becomes harder when the formalization
target is a 940-page PDF that has no TeX source.

I have developed a great amount of trust in my custom
tooling and bespoke harness, and by extension, my agents.
Because of this, I felt it appropriate to elide many of 
the normal continuous integration tasks you find in normal
Lean 4 projects. I simply feel confident that deferring
them will not waste my time.

Finally, the challenge and complexity of this task
excited me. Not only does `patel.codes/godel` export
a dead-simple interface for writing workflows in a
graph format, it also actuates a self-improvement
loop wherein the program is permitted to change its
own source code in response to evidence it needs to
evolve.[^3]

I had spent much of the first day building an
intuition for which parts of the manuscript to hand
to my agents overnight. I had plans to focus on the
parallel development of the earlier chapters when I
woke up, but I surmised that they were not risky to
the development of the proof argument itself.

Instead, the later chapters seemed to be more worth
spending time and tokens on, especially as I slept.

For 18 hours, all was quiet. The program and its
self-described agents executed autonomously.

## Convergence

The following morning, I reviewed some of the curated
outputs and started to think that the later chapters
might not close. After all, the manuscript was missing
some key sections; however, the repairs were hoped to
be routine, elementary, and/or trivial.

I have been a member of the `leanprover` Zulip
for some short time now. I stumbled across a
thread titled
["Formalising Masullo's proof of GRH"](https://leanprover.zulipchat.com/#narrow/channel/113488-general/topic/Formalising.20Masullo.27s.20proof.20of.20GRH/with/642314625)
some 18 hours after starting my formalization.

Eagerly, I read the thread and discovered that
two other folks (who are mathematicians) had
championed similar efforts:

1. [Masullo: The Music of the Primes — Riemann Hypothesis specialization (Prove2Me)](https://prove2.me/missions/Masullo%3A_The_Music_of_the_Primes_%E2%80%94_Riemann_Hypothesis_specialization)

2. https://github.com/mccorvie/riemann-masullo

The former effort fizzled out due to contamination
of the arguments from Alpöge's proof being used to
"repair" Masullo's manuscript. It was retired shortly
thereafter I discovered it with following disclaimer:

> **DANGER – DO NOT TRUST THIS PROJECT!**

Up until this point, the `mccorvie/riemann-masullo`
project only[^4] had around 20 contributors. As the day
went on, I became more sure of a block. As a complete
non-expert, I flocked to the Zulip thread and sent
my first message:

> **neal:**
>
> Hi, nearly 24 hours ago I started one of my self-improving programs with the goal of closing this proof and creating a final artifact that is useful for human expert attention: It's presently available at https://github.com/thatnealpatel/grh
>
> My read is that https://github.com/mccorvie/riemann-masullo is canonical for contributing. I don't want to add noise. I assume an independent project trying to close the same goal is welcome if I curate the boundary between my own project and what might be useful for `mccorvie/riemann-masullo`?

A short while later, [Ryan McCorvie](https://mccorvie.org)[^5]
reached out to me personally. He explained where he
saw an opportunity to vendor and lift some of my
completed formalizations and repairs. We exchanged
a few messages, and I was beyond ecstatic to go from
benchmarking a personal abstraction to contributing
to the now[^6] canonical formalization[^7] of Masullo's work.

Beyond the vendored lifts, the direction I chose
to take my project directly helped[^8] develop further
the arguments required to collect and expose all of
the gaps in the manuscript.

## Closing thoughts

In the end, this experience was beyond thrilling
and rewarding. Open source software continues to
be extremely special to me, and the warm welcomes
of the folks in the `leanprover` Zulip made this
experience all the more special.

As soon as I was sure[^9] that McCorvie's project
would be the de-facto canonical formalization, I
shifted my efforts towards building out more tooling[^10]
and developing alternative mathematics at each
critical juncture in Massulo's manuscript, starting
with page 11.

I'll continue to keep `thatnealpatel/grh` up to
date, perhaps with a follow on `thatnealpatel/erh`
soon.


\
\
\
<br>
 
[^1]: That significant doubt cleared up on November 25, 2026: https://github.com/lsernau/grh-lean

[^2]: For example,
[*A logarithmic bound for A400000*](/words/bounding_the_mean_height_of_a400000.html),
[*Proving Kimberling's harmonic-floor conjecture*](/words/proving_a108211_harmonic_floor.html), and
[*Refuting two prime-counting conjectures*](/words/prime_counting_counterexamples.html).

[^3] As it turned out, this entire exercise taught me *a lot* about
how difficult it is to define good self-improvement nodes in the graph.
I plan to write this up as a standlone post at a later time.

[^4] A day later (on Sunday, November 22), the project hit [the front page of HN](https://news.ycombinator.com/item?id=50605045) which grew its contributor base exponentially.

[^5] I asked if he would be comfortable with being referenced here.

[^6] Masullo (author) and Conrad (reviewer) have since reached
out to McCorvie to discuss how to use the formalization.

[^7] For example,
[mccorvie/riemann-masullo#6071](https://github.com/mccorvie/riemann-masullo/pull/6071#issuecomment-7117160647),
[mccorvie/riemann-masullo#6071](https://github.com/mccorvie/riemann-masullo/pull/6071#issuecomment-7118026522),
[mccorvie/riemann-masullo#6133](https://github.com/mccorvie/riemann-masullo/pull/6133), and
[mccorvie/riemann-masullo#6389](https://github.com/mccorvie/riemann-masullo/pull/6389)

[^8] For example,
[disk factorization and averaging argument](https://github.com/mccorvie/riemann-masullo/blob/ef8ada3cd3b5ce8002f5f2d8bcbc20cec85752d7/RiemannMasullo/Ch01_Introduction/Sec4.lean#L15203-L15206),
[non-trivial character-case for global converse theorem](https://github.com/mccorvie/riemann-masullo/blob/ef8ada3cd3b5ce8002f5f2d8bcbc20cec85752d7/ERRATA.md#L157), and
[zero-free disk estimate for the quartic Dirichlet zero proof](https://github.com/mccorvie/riemann-masullo/blob/ef8ada3cd3b5ce8002f5f2d8bcbc20cec85752d7/RiemannMasullo/ForMathlib/NumberTheory/LSeries/DirichletZeros.lean#L12-L64)

[^9] From the time he reached out to me until the evening of Saturday,
November 21, I was not yet convinced that contamination of other proofs
arguments would be a non-issue.

[^10] Some of this is already visible in my revamp of [`patel.codes/leandoc`](https://pkg.go.dev/patel.codes/leandoc); though, this deserves a post in its own right.
