// Package investigate checks an agent's explanation of a gap against the
// sources of the project. The checker uses no AI and prefers to reject: an
// accepted trace means the cited code exists and the steps connect, never that
// the reasoning is right.
//
// # What this checker does not prove
//
//   - That the path runs: dead code, conditions, profiles and configuration are
//     not analysed, and neither is which implementation is wired in.
//   - That the caller sends what a deeper method or an error branch returns: the
//     status may be discarded or replaced on the way.
//   - That an exception reaches its handler when something outside the steps
//     stops it, such as a try around a caller that the trace does not include
//     or Python's contextlib.suppress.
//   - That no nearer handler exists in a file that was not read, because it is
//     excluded or too large, or in a library.
//   - That a NestJS exception filter is registered.
//   - That a "status" method belongs to a response: "x.status(409)" on a domain
//     object, quoted with a return statement, counts as a status.
//   - Which of several operations that share a gap the steps serve: the
//     operation of the conclusion is only checked to be one the gap names.
//
// # A known limit of stopping an agent
//
// On Windows the agent runs in a job object, so its processes end when
// ApiWitness ends, however it ends. Elsewhere it runs in a process group that
// ApiWitness kills when it finishes or is stopped with Ctrl+C, SIGTERM or
// SIGHUP, which a closed terminal sends. When ApiWitness is killed (SIGKILL),
// the agent and what it started may keep running.
package investigate
