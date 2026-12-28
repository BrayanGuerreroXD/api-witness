import { useCallback, useState } from "react";

interface State<T> {
  past: T[];
  present: T;
  future: T[];
}

/** A value with undo and redo (DK-10). */
export function useHistory<T>(initial: T) {
  const [state, setState] = useState<State<T>>({ past: [], present: initial, future: [] });

  const set = useCallback((next: T) => {
    setState((s) => ({ past: [...s.past.slice(-99), s.present], present: next, future: [] }));
  }, []);
  const reset = useCallback((value: T) => setState({ past: [], present: value, future: [] }), []);
  const undo = useCallback(() => {
    setState((s) => {
      const previous = s.past.at(-1);
      if (previous === undefined) return s;
      return { past: s.past.slice(0, -1), present: previous, future: [s.present, ...s.future] };
    });
  }, []);
  const redo = useCallback(() => {
    setState((s) => {
      const [next, ...future] = s.future;
      if (next === undefined) return s;
      return { past: [...s.past, s.present], present: next, future };
    });
  }, []);

  return {
    value: state.present,
    set,
    reset,
    undo,
    redo,
    canUndo: state.past.length > 0,
    canRedo: state.future.length > 0,
  };
}
