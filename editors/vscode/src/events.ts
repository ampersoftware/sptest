/** One entry of the SourcePawn call stack of a failed test, innermost first. */
export interface StackFrame {
    function: string;
    /** Absolute path, missing when the plugin has no debug info for the frame. */
    file?: string;
    /** 1-based line, missing when the plugin has no debug info for the frame. */
    line?: number;
}

/** One error or warning the compiler reported. */
export interface Diagnostic {
    file: string;
    /** 1-based. */
    line: number;
    endLine?: number;
    /** 1-based; missing when the compiler did not point at a column. */
    column?: number;
    severity: 'error' | 'warning';
    code?: string;
    message: string;
}

/** How often each line with code of one plugin file ran, keyed by 1-based line. */
export interface FileCoverage {
    path: string;
    lines: Record<string, number>;
}

/**
 * One line `sptest test --json` writes. The action says which other fields
 * are filled; see internal/cli/commands/test_event.go for the full list.
 */
export interface SptestEvent {
    action: 'compile' | 'compiled' | 'compile-fail' | 'run' | 'result' | 'coverage' | 'error' | 'summary';
    file?: string;
    test?: string;
    tests?: string[];
    status?: 'passed' | 'failed' | 'skipped';
    /** Seconds. */
    elapsed?: number;
    message?: string;
    stack?: StackFrame[];
    warnings?: string[];
    diagnostics?: Diagnostic[];
    coverage?: FileCoverage[];
    total?: number;
    passed?: number;
    failed?: number;
    skipped?: number;
    warned?: number;
    compileFailed?: number;
}

/** Reads a line of `sptest test --json` output, or returns undefined when it is not an event. */
export function parseEvent(line: string): SptestEvent | undefined {
    const text = line.trim();
    if (!text.startsWith('{')) {
        return undefined;
    }
    try {
        const event = JSON.parse(text) as SptestEvent;
        return typeof event.action === 'string' ? event : undefined;
    } catch {
        return undefined;
    }
}

/** Splits a stream of chunks into the lines they make up. */
export class LineSplitter {
    private pending = '';

    /** Adds chunk and returns the lines it completed. */
    push(chunk: string): string[] {
        this.pending += chunk;
        const lines = this.pending.split(/\r?\n/);
        this.pending = lines.pop() ?? '';
        return lines;
    }

    /** Returns what is left after the last newline, emptying the splitter. */
    flush(): string[] {
        const rest = this.pending;
        this.pending = '';
        return rest === '' ? [] : [rest];
    }
}
