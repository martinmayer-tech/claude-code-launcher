# Scope: tui

## In scope

- The model, keys, and views for the project, session, and past-session lists.
- The `Backend` interface and the 2-second refresh.
- The cast: happy, sleepy, and dizzy Mochi, Neko, Hamu, and the bye wave.
- The blink timer, the animation timer, and the motion option.

## Out of scope

- A Go module for spring motion, such as `harmonica`.
- Changing the Remote Control setting.
- Any data store.

## Deferred

- Hub handling waits for step 5, which removes the hub.
- Piyo the chick waits for a TUI key that runs `ccl update`.
- A waiting-for-input state waits for a registry status that reports it. Sleepy Mochi shows an exited session until then.
