# Taskmaster

Taskmaster is a program that watches over other programs for you. You tell it, in a simple config file, which programs you want running, how many copies of each, and what to do if they crash — and Taskmaster takes care of the rest: starting them, restarting them when they fail, and stopping them cleanly when you ask.

It's inspired by a real, widely-used tool called `supervisord`.

---

## What problem does this solve?

Imagine you have a few programs that always need to be running — a web server, a background worker, a script that processes data. Normally, if one of them crashes, nobody notices until something breaks. You'd have to manually check if it's still running, and manually restart it if it died.

Taskmaster does this job for you, automatically, all the time, in the background.

---

## How it's built

Taskmaster is actually two separate small programs working together:

- **The daemon** — this is the "brain." It runs quietly in the background, reads your config file, starts all the programs you asked for, and keeps an eye on them forever, restarting anything that crashes.
- **The control shell** — this is what *you* type into. It's a simple command-line tool where you can ask the daemon things like "how are my programs doing?" or tell it "stop this one" or "restart that one."

These two talk to each other behind the scenes, so you never interact with the daemon directly — you just use the control shell, and it relays your requests to the daemon and shows you the replies.

---

## What you can do with it

- **See the status** of every program you're supervising — is it running, stopped, crashed?
- **Start, stop, or restart** any program on demand.
- **Reload your configuration** while everything is still running — add a new program, remove one, or change settings — without needing to shut the whole thing down and start over. Programs you didn't touch keep running undisturbed.
- **Stop everything at once**, cleanly, when you're done.

---

## What the configuration file lets you control, per program

- What command actually starts the program
- How many copies of it should run at the same time
- Whether it should start automatically the moment Taskmaster launches
- Whether it should be restarted if it crashes — always, never, or only if it crashes unexpectedly
- Which exit codes count as "it finished normally" vs "it crashed"
- How long it needs to stay running before you trust that it actually started successfully
- How many times to try restarting it before giving up entirely
- Which signal to use to ask it to shut down politely, and how long to wait before forcing it to stop
- Where its output should go — a file, or just thrown away
- Any environment variables it needs
- Which folder it should run from
- What file permissions it should use when creating files

---

## What happens if a program keeps crashing?

Taskmaster doesn't just restart something forever without limits. If a program is configured to restart on crash, Taskmaster will try again, but not instantly — it waits a moment between each attempt, so a genuinely broken program doesn't get relaunched thousands of times a second and overwhelm your computer. If it still can't stay running after a limited number of tries, Taskmaster gives up and marks it as permanently failed, rather than trying forever.

---

## Extra things this version adds, beyond the basic requirements

- **Runs supervised programs with reduced privileges.** Even though Taskmaster itself needs elevated access to manage things properly, the actual programs it runs are given only the minimum permissions they need — so if one of them misbehaves, it can't do much damage.
- **A proper background/foreground split.** As described above, one part quietly does all the real work in the background, and a separate, lightweight tool is what you actually type commands into.
- **Better logging.** Important events — a program starting, stopping, crashing, or being permanently given up on — get written to the system's logging service, not just a plain file, so they're easier to monitor alongside everything else happening on the machine.
- **Memory limits.** Each program can be given a maximum amount of memory it's allowed to use. If it tries to use more, it gets shut down automatically — protecting the rest of your system from one runaway program using up everything. You can also check, at any time, how much memory a running program is currently using.



