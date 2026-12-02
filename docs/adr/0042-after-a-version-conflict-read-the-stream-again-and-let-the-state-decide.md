# 0042. After a version conflict, read the stream again and let the state decide

- Date: 2026-12-02

## Context

This ADR amends [ADR-0003](0003-event-sourcing.md). ADR-0003 gives optimistic concurrency: when two appends use the same expected version, one of them fails with a version conflict. It does not say what the caller does after the conflict.

A version conflict tells only that a different writer appended to the stream after the read. It does not tell which event that writer appended. One stream can have many writers. For example, a collection run, a notification, a notice from a bank and a withdrawal by the member all append to the stream of one consent of the data recipient.

Handle decides from the state if a command is valid. For example, handle refuses a second notice for one arrangement, because the state already has the first notice.

Code that changes a version conflict into a business refusal, for example "a second notice", is incorrect when the stream has more than one kind of writer. A notice that arrived during the append of a collection run got 422, and the bank then did not send it again. The data recipient continued to collect after the bank ended the arrangement.

There are two kinds of expected version:

- **A version from outside the request.** For example, an operator edits a participant in the console of the Register, and the edit includes the version that the operator saw. A conflict then tells the operator that the participant changed after they read it. The operator must read it again before they decide.
- **A version from a read in the same request.** The request read the stream a few milliseconds before the append, and no person saw that version. A conflict tells only that a different writer was faster.

The options for the second kind were:

- **Wait, then try again.** A wait helps when the other writer still holds a resource. A version conflict occurs only after the append of the other writer committed, so a new read sees that append at once. A wait only makes the request slower.
- **Read again and handle again, with no wait.** Handle then decides on the new state.

## Decision

When the expected version comes from a read in the same request, the caller reads the stream again after a version conflict and runs handle again on the new state, with no wait. Only the state refuses a command, never the conflict itself. `pkg/eventsourcing` gives this behaviour, so that each service uses one implementation.

The caller tries a limited number of times. When the conflict continues, the caller returns the version conflict as an error, not as a business refusal. A system that calls the service can then try again, because an error is not a final answer.

When the expected version comes from outside the request, for example from an operator, the caller returns the conflict to the person or the system that gave the version. That person or system reads the stream again and decides again.

## Consequences

- A new kind of writer on a stream does not change the result of the commands of the other writers.
- The meaning of a duplicate request, for example a second notice, is in handle, which has tests with no store. It is not in the error handling of the app layer.
- A command can run handle more than one time. Handle is pure ([ADR-0003](0003-event-sourcing.md)), so this has no side effects. A write in the append transaction also runs again, and a refused append writes nothing.
- A stream that many writers append to at the same time can make a request fail after the last attempt. The request then returns an error, and the caller tries again later.
