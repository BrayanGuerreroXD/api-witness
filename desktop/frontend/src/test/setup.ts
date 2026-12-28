/* Runs before every unit test file. */
import { configure } from "@testing-library/react";

// Testing Library gives up on an element after one second. A screen test draws
// the whole window in jsdom, and on a shared build machine that second was not
// enough once: the answer of an agent had not been drawn yet. The cause is
// inferred; it was not reproduced. This stays below the five seconds a test has.
configure({ asyncUtilTimeout: 4000 });
