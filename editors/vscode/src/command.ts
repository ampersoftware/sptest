/** What one `sptest test` run is asked to do. */
export interface TestRunOptions {
    /** The test file to run. */
    file: string;
    /** The tests of it to run; undefined runs them all. */
    tests?: string[];
    coverage: boolean;
    /** The user's sptest.args setting. */
    extraArgs: readonly string[];
}

/** Returns the arguments for `sptest` that run options with JSON output. */
export function testArgs(options: TestRunOptions): string[] {
    const args = ['test', '--json', ...options.extraArgs];
    if (options.coverage) {
        args.push('--coverage');
    }
    if (options.tests !== undefined) {
        args.push('--run', runPattern(options.tests));
    }
    args.push(options.file);
    return args;
}

/** Returns a regular expression for --run that matches exactly the names given. */
export function runPattern(names: readonly string[]): string {
    const escaped = names.map((name) => name.replace(/[\\^$.*+?()[\]{}|]/g, '\\$&'));
    return `^(?:${escaped.join('|')})$`;
}
