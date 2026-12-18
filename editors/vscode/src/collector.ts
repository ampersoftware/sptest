import type { FileCoverage } from './events';

/** Adds up coverage events of several runs: counts of the same line are summed. */
export class CoverageCollector {
    private readonly files = new Map<string, Map<number, number>>();

    add(files: readonly FileCoverage[] | undefined): void {
        for (const file of files ?? []) {
            let lines = this.files.get(file.path);
            if (lines === undefined) {
                lines = new Map();
                this.files.set(file.path, lines);
            }
            for (const [line, count] of Object.entries(file.lines)) {
                const number = Number(line);
                lines.set(number, (lines.get(number) ?? 0) + count);
            }
        }
    }

    /** Returns each file's lines with code and how often they ran, in line order. */
    entries(): [string, Map<number, number>][] {
        return [...this.files.entries()].map(([path, lines]) => [
            path,
            new Map([...lines].sort((a, b) => a[0] - b[0])),
        ]);
    }
}
