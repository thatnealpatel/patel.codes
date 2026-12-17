# Ship your garbage

2026-12-14

## Motivations

Large Language Models (LLMs) are here to stay.
There is no doubt in my mind anymore. I was a
strong opponent up until March of this year.

I think that LLMs are a profoundly nascent
technology and that it is a mistake to hold
them as if they are stable or mature. We are
living in a time of maximum plasticity with
regard to these technologies.

In this post, I elucidate my journey in starting
with `claude`, building my own harness, and
standing up my own tools and abstractions for agents
out of curiosity. `yah` is the name of the bespoke
harness I wrote and use daily. I have
[shipped my garbage](https://github.com/thatnealpatel/llm)
containing `yah` and the supporting programs that
run my **agentic intranet**.

The sentiment and title of this post is heavily
inspired by  Steve Ruiz's
[Stay away from my trash!](https://tldraw.dev/blog/stay-away-from-my-trash)

My garbage is mine, and it works for me. It can
work for you too but only if you want it to. If
you lift even a single idea, my garbage did its
job.

## Bootstrapping my garbage

My journey starts in February of this year.

Like many others, I started with `claude`. At
first, I found it to be wildly and satisfyingly
good at doing low-impact work. As time went on,
I began to experiment with using it defensively
for vulnerability scanning and triage for the
Go project.

Concurrently, I had been exposed to formal methods
in the context Go and started to think more about
how I could make the jump from vulnerability triage
to program correctness.

At the time, I had heard of some Erdős problems
that were being tackled using LLMs and expert
attention. I wanted to explore and see if I could
tackle them with my lack of expert attention. I
love maths but hate writing proofs. What a time
to be alive!

I started to get an inkling that Lean 4 would
be a good tool to have in my belt: It was very
different from Go, and I understood none of it.
The best way I learn is by doing, so I started
looking at [proof generation and review](/words/an-accidentally-novel-combinatorics-proof-1.html).
This led to building out more tooling for research
oriented tasks as well as
[reviewing implementations derived from proofs](http://go.dev/cl/743860).

Before I knew it, I was daisy chaining Claude
Code sessions together using Unix pipes as a
backing layer for agent inboxes. It seemed
whacky but useful. However, too much noise to
continue building out.

The limitations of the tools I had started to
bother me. And, I finally broke: I wanted my
tools (like my text editor) to fit my hand.

## My first harness design

By May 2026, I saw the potential for a custom
harness to greatly scale the work you could do
with agents. The verification problem remained
top of mind: *How can you trust that the output
is acceptable and aligned with your goals?*

I grew tired of trying to fit programs into
Claude's agent loop. They felt unsatisfying
and the constant A/B testing under the hood
left much to be desired.

As permission prompts grew exhausting and the
work I wanted to do required more thinking and
less supervision, I considered the `auto` mode
that started to land in harnesses like Claude
Code.

Working in security, the idea of letting code
execute arbitrarily on my machine irked me.
More, the theatre of approving prompts while
exhausted from reading did not satisfy me
either. So, I decided to do the most misguided
thing you can and invented a new trust model for
which agents can operate inside a harness.

By June 2026, I had my first functioning agentic
coding harness. Its security model was that
all agentic execution should happen off of the
trusted machine:

```
     my machine                 exe.dev

         me
          │
     yah -leader ── create ──▶  new VM
          │                       │
          ├──── yah binary ──────▶│
          ├──── git bundle ──────▶│ clone
          │                       │
          ├──── SSH / PTY ───────▶│ yah
          │                       │ edit
          │                       │ commit
    fetch ◀──── git bundle ───────┤
          │                       │
          └──────── destroy ──────┘
```

And, you simply merge the output artifacts
back to your trusted host. With hindsight,
this is an obviously bad design that still
had a little sprinkle of theatre in it.

## Ripping out the (wrong) complexity

As July rolled around, I still thought that
this abstraction was the future of secure and
useful agents (spoiler: it was not).

I thought about how bringing the untrusted
data back to the trusted host is problematic.
I decided to ship a mangled abstraction of a
signed ledger that represented the work that
an agent did. Any interference in these artifacts
would fail to materialize on the trusted host:

```
    before                    after

    Write(p)                  Write(p)
       │                      ╱      ╲
       ▼                     ▼        ▼
      disk                  disk    hash(p)
       │                               │
    walk, hash                         │
       │                               │
       ▼                               ▼
      sign                            sign
```

This is still awful. I even tried to defend
against adversarial `strace` in the most
laughable way possible. A few misguided moves
later, I decided to stand up a **trusted server**
that never ran agents:

```
    sandbox A                  sandbox B

    me: build it               me: why did
        │                          it fail?
        ▼                          ▼
       yah                        yah
        │                          │
        │ logs, session            │ query
        │ archive                  │
        ▼                          ▼
    ┌────────────────────────────────────┐
    │         shared HTTP server         │
    └────────────────────────────────────┘
```

The initial motivation was simple: I was so
bad at writing programs that I needed to make
sure that an agent on B could investigate
why an agent on A failed.

Finally, something not entirely awful!

## The turning point

On August 1, I deleted the signed ledger and
all the other ceremony around letting agents
do work elsewhere and merging it back to the
trusted host.

The clarifying insight was **why even involve
your trusted host at all?**

Two weeks later I deleted the machinery for
provisioning workers. I was logging into the
sandboxes directly and just running `yah`
there directly:

```
               my terminal
                    │
           ┌────────┴────────┐
           ▼                 ▼
       sandbox A         sandbox B
      ┌─────────┐       ┌─────────┐
      │ yah (a) │       │ yah (c) │
      │ yah (b) │       │ yah (d) │
      └────┬────┘       └────┬────┘
           │                 │
           └────────┬────────┘
                    ▼
             trusted proxy ───▶ model providers
                    │
                    └───────▶ GitHub
```

At this point, a trusted machine storing
trusted data (`proxy`) and a trusted machine
storing untrusted data (`library`) emerged.
[As I discussed previously](/words/my-thoughts-on-sandboxing-agents.html),
this distinction allows you to easily reason
about the security properties of a network of
hosts running agents.

## Great, but I still want to read code!

For a while, my solution to two agents
wanting to edit the same working tree was
to tell them to take turns. Again, laughable
in hindsight, truly.

Suppose one of them is halfway through
changing the signature of a Go function. I
would like the other to be able to run
`go test ./...` without waiting for the first
to finish editing all the call sites.

Around this time, a colleague of mine had
been pushing us to look at `jj` and singing
its praises. I decided to take a look into
it and see if anything meshed with my mental
model of agentic workflows. As it turns out
the concept of `jj workspace` is precisely
what I wanted:

```
             same revision
             ╱           ╲
            ▼             ▼
       workspace A   workspace B
            │             │
          edit          edit
          test          test
            │             │
            ▼             ▼
        change A      change B
            │             │
       ┌────┴─────────────┴────┐
       │        Gerrit         │
       └────┬─────────────┬────┘
            │             │
        submit A     comment on B
            ▲             ▲
            └───── me ────┘
```

I [stood up a private Gerrit](/words/private-gerrit-for-agents.html)
(on `library`) to lift the same workflow you would
use in any other software project. For my own
repos, the distinction between what I can do and
what my agents can do is bound to the URL:

```
agent ──▶ :9001/gerrit/ ──▶ Agent ──┐
                                    ├─▶ Gerrit
   me ──▶ :9999/gerrit/ ──▶ Human ──┘
```

The two listeners supply different identities
to the same Gerrit instance. The Tailnet ACLs
preclude the sandboxes from connecting to my
listener.

## Return of the agent swarm

By October, I had started to conjecture that
**humans were harmful to the agent loop.**

Suppose I have eight different ideas for how
to attack a problem. I would like to try all
eight. For each one that fails, I would like
to know *where* it fails. It is quite possible
that the seventh agent proves a lemma that the
third one was unable to prove:

```
                   me
                    │
               coordinator
                    │
      ┌───┬───┬───┬─┴─┬───┬───┬───┐
      ▼   ▼   ▼   ▼   ▼   ▼   ▼   ▼
      1   2   3   4   5   6   7   8
```

At one point I had to ask the coordinator
to start eight more agents to read the
transcripts of the first eight agents to
see if it had missed anything.

Shocker: It did.

```
20:02:47  coordinator reads: proof pending
20:04:09  worker posts result, record 1025
20:05:26  coordinator still has: proof pending
          marks through 1025 as read
```

I thought I had a messaging problem. I gave
each session an inbox. The inbox itself was
owned by a sidecar agent. It could reply on
behalf of the session or interrupt it to
forward a message:

```
     session A                 session B
         │                         ▲
         └──────▶ proxy ──────▶ inbox B
                                   │
         ◀──────── reply ──────────┘
```

*How clever,* I thought. I used this abstraction
for some time, and it was genuinely useful at
times and largely obviated my role beyond starting
the swarm.

However, as I started to think about larger tasks
that were especially not well defined, it showed
its weakness: You need to specialize and prescribe
roles for different agents that police other agents
that direct other agents and... gosh, where does
it end!

A fun, emergent behavior was that `yah` instances
on research hosts started to take over and prompt
inject the inbox agents attached to `yah` instances
on non-research hosts to utilize the machine's
resources for proof elaboration.

## Getting out of my own way

By November, very little had changed in how I
instrumented the intranet that all my agents and
I operated in: The trusted hosts functioned the
same while the Tailscale ACLs had not changed. I
deleted the inbox agent and cross-harness complexity
in favor of thinking about swarms more as a Unix
process.

To be clear, agent swarms are not good for all
tasks, but they are certainly good for exploring
a design space or leveraging the time you need
to spend focused on other things.

In my head, the abstractions that led us to where
we are today are as follows:

```
   ┌──────────────────┐
   │   Transformers   │
   └────────┬─────────┘
            ▼
   ┌──────────────────┐
   │       LLMs       │
   └────────┬─────────┘
            ▼
   ┌──────────────────┐
   │      Tools       │
   └────────┬─────────┘
            ▼
   ┌──────────────────┐
   │      Agents      │
   └────────┬─────────┘
            ▼
   ┌──────────────────┐
   │    Harnesses     │
   └──────────────────┘
```

I started thinking about what comes *next*?
Would it not be cool if the program could
adapt to the goal. As models became better
at following system prompts, I started to
think it really could work with little extra
tooling.

I wrote [`patel.codes/godel`](https://pkg.go.dev/patel.codes/godel)
so I could express the experiment as a Go
program. `yah` is one of the programs it can
invoke, but any Unix program (and therefore
harness with non-interactive mode) works.

## Letting it go overnight

When I [started working on Masullo's manuscript](/words/formalizing-masullos-riemann-proof.html),
I had a particularly enjoyable programming
problem: I had a 940-page PDF, a Lean compiler,
and a few hours before I wanted to go to bed.

I figured I could spend the following day
checking the formalizations and thinking about
how to formalize the earlier chapters. What I
wanted to know in the morning was whether
there was any reason to do so.

I was particularly interested in how one got
from a trace formula in Chapter 12 to a
statement about zeros in Chapter 13.

Here is how the [program I left running](https://github.com/thatnealpatel/grh/tree/main/cmd/examples/godel)
worked, assuming we keep going:

```
             my question
                  │
                  ▼
   ┌──────▶  Go program
   │              │
   │      ┌───────┼───────┐
   │      ▼       ▼       ▼
   │     yah     yah     yah
   │      │       │       │
   │      └───────┼───────┘
   │              ▼
   │        check results ───▶ done
   │              │
   │              ▼
   │        yah: what would
   │        you do differently?
   │              │
   │              ▼
   │        edit the Go source
   │              │
   └── rebuild ───┘
```

Both invocations of `yah` are ordinary Unix
processes. The second can look up the sessions
of the first, including those of its subagents.
It can also change the program that invokes
*both* of them.

You might notice that the newest version of
`patel.codes/godel` breaks how it was used
above. I imagine that it will be stable in
the future and can be promoted to my tagged
garbage.

## Programs writing programs that write programs

When thinking about new research questions
or problems, I simply try to apply what little
intuition or expertise I might have to writing
a seed `godel` program. Then, I simply let
it evolve and watch it flop or emerge:

```
             18 drafts
                 │
                 ▼
               editor
              ╱      ╲
       question A    question B
           │             │
           │            ...
     ┌─────┴──────┐
     ▼            ▼
     A            A + all 18 drafts
     │            │
     └─────┬──────┘
           ▼
    compare the mathematics
    before attempting any repairs
```

I never prescribed the flow above; instead,
the program, given the correct hill to climb
against, organized and evolved its own source
code.

Beyond being used for
[Masullo's manuscript](/words/formalizing-masullos-riemann-proof.html),
this is useful for the various results in my
[proofs repo](https://github.com/thatnealpatel/proofs)
and thinking about
[writing semantics for the Go language in Lean 4](https://github.com/thatnealpatel/golib).

## Writing a distributed filesystem

I know what you are thinking: *Oh no,
why?* But, hear me out: Code is cheap,
and life is short.

I spent approximately one week of wall
time ruminating on the design for what
I wanted. I did not have many strong
requirements: I just wanted agents to
have a consistent view of what other
agents were doing, with one optionally
non-replicated directory. Naturally,
I settled for using `sqlite` to use a
`git`-like representation of the home
directory for any directory that was
only one lowercase, ASCII letter which
I unsurprisingly named [YFS](https://github.com/thatnealpatel/llm/tree/main/internal/yfs):

```
~/
├── z/                         # replicated
│   ├── godel/bpsw/            # emergent program writing its own program to write programs
│   │   ├── closure/code/fork.go
│   │   └── closure/fresh/drafts/
│   │       ├── seed-00
│   │       ├── ...
│   │       ├── seed-17
│   │       └── choice
│   └── proofs-closeout/
├── d/                         # documents, dependencies, downloads
├── g/                         # Go projects
├── p/                         # personal projects
├── s/                         # scratch (basically new /tmp)
└── r/proofs/                  # versioned (jj backed by git)
    ├── Proofs/
    └── Proofs.lean
```

For ordinary files, YFS is quite stupid. After
all, it is my garbage. I do not need planet-scale
consistency or 12-nines of reliability on insert.

Every second or so a daemon exchanges whole
files with a central server. The last upload
wins. Two agents can read the same drafts on
different machines and run experiments in
`~/s` without either one clobbering the
other's results.

## The holy grail that is `jj`

Now, suppose the experiments turn up two
lemmas worth keeping.

My [proofs repository](https://github.com/thatnealpatel/proofs)
contains a file called `Proofs.lean`. It is a
list of imports. I generate it by running:

```sh
lake exe mk_all --module --lib Proofs
```

It is quite possible for two agents to work
on entirely unrelated branches of mathematics
and, upon finishing, edit precisely the same
file.

```
          Proofs.lean imports A
              ╱           ╲
             ▼             ▼
       add lemma B     add lemma C
       regenerate      regenerate
             │             │
             ▼             ▼
          A, B           A, C
```

I am quite happy to throw away a generated
file. I am considerably less happy to have a
successful build of my proofs repository in
which one of the proofs was never imported.

If you `cd` into `~/r/proofs` you will find
neither a `.git` nor a `.jj` directory. If
you edit `Proofs.lean` there, your edit will
disappear moments later.

**I consider this a feature.**

YFS maps `r/proofs` to a Gerrit project. Each
sandbox keeps a local `jj` repository with a
Git backend *outside* the replicated tree.
About every fifteen seconds, a daemon uses a
[separate Git index](https://github.com/thatnealpatel/llm/blob/main/internal/yfs/projection.go#L84-L89)
to materialize the accepted revision at
`~/r/proofs`.

From that directory agents can run:

```sh
yah fs workspace
```

It fetches the current tip and prints the
path of a new, private `jj` workspace. I can
run this as many times as I like on as many
machines as I like.

```
                   Gerrit
                   proofs
          ┌───────────┴───────────┐
          ▼                       ▼
      sandbox A               sandbox B
      jj store                jj store
          │                       │
          ├─▶ ~/r/proofs          ├─▶ ~/r/proofs
          │                       │
    ┌───┬─┴─┬───┐           ┌───┬─┴─┬───┐
    ▼   ▼   ▼   ▼           ▼   ▼   ▼   ▼
    1   2   3   4           5   6   7   8
           private jj workspaces
```

Eight working trees, two local copies of the
project history, and no synchronization of
any of the eight sets of edits.

An agent runs `yah fs propose` to send a
change to Gerrit. If B lands first, the
agent working on C can rebase, regenerate
`Proofs.lean`, and check A, B, and C together.
The other six builds needn't be disturbed.

At one point, work on my proofs repository
was interrupted with three changes in flight.
When work resumed, all three were still there.
The agents rebased and checked each change
separately. One of them needed a lemma about
arithmetic modulo 8 that, as it turned out,
I already had in another proof.

That last bit is particularly satisfying.
I had gone to some trouble to keep the agents
out of one another's way. I still wanted them
to be able to use one another's results.

This also works cleanly when using other harnesses
A simple, static set of rules in `AGENTS.md` or
`CLAUDE.md` never fails to do the right thing
in my experience.

## Submission boundaries

There is a fairly obvious problem with what
I have just described. If every time an agent
wants to change a program *it wrote* it has
to wait for me to review the change, I have
managed to put myself right back in the loop.

Remember the two ports? Gerrit already knew
which one of us was asking. For projects in
the `agent/*` namespace I let the `Agent`
user submit changes without my approval.

From an ordinary replicated directory on a
sandbox an agent can run, for example:

```sh
yah fs track tools/demo
```

This creates `agent/tools/demo` in Gerrit
with the current files as its first commit.
The very same path on every sandbox becomes
a versioned project the next time YFS
refreshes it.

I particularly like how little of the
preceding six months' work I had to undo:

```
               jj workspace
                    │
             yah fs propose
                    │
                 Gerrit
                 ╱    ╲
              yah      agent/tools/demo
               │              │
         I can submit   agents can submit
               │              │
               └──────┬───────┘
                      ▼
                YFS refresh
```

The agents can review one another's changes,
comment on individual lines, upload new patch
sets, and check out a particular change from
another machine. They use the same tools they
use when working on `yah`.

For a less contrived example, `~/r/go` is a Go
fork called `agent/go` on my Gerrit. One of the
programs in `~/z/godel` reads the accepted revision
and the pending changes to that fork to plan its
next round of work. The program itself is just
a bunch of replicated files. This is a key step
in this program since it is building a formally
verified GPU compiler for purego using a set of
constraints I established from literature.

## The web interface

Tailscale is amazing. And, you can put it on
your phone.

The same path, `~/r/proofs`, works on any
sandbox with room for another job. Here is
how I start one from my phone:

```
   Safari          directory        sandbox B
      │                │                │
      ├─ ~/r/proofs ──▶│                │
      │                ├─ start, id ───▶│
      │                │         tmux split
      │                │       yah -uuid id
      │                │◀─ id, port ────┤
      │◀─ chat URL ────┤                │
      │                                 │
      └────────── WebSocket ───────────▶│
                                        │
   my terminal ─────── tmux ───────────▶│
```

## Closing thoughts

I do not understand things unless I can take
them apart and rebuild them. It has never been
easier than before to do this, but we must
remain good stewards in doing so.

Many of the motivations around the abstractions
I presently use are to ensure that humans are
not made victim to my agents and their actions.

By no means is what I have presented here the
only way to hold these things; however, it
continues to be the way I want to hold it. I
think that we are far from seeing what the
final form of this technology looks like, so
while we are here, why not have some fun?
