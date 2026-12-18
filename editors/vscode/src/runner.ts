import { spawn } from 'node:child_process';
import * as path from 'node:path';

import * as vscode from 'vscode';

import { CoverageCollector } from './collector';
import { testArgs } from './command';
import { Diagnostic, LineSplitter, parseEvent, SptestEvent, StackFrame } from './events';
import { TestTree } from './tree';

/** The coverage of one plugin file, with how often each of its lines ran. */
export class SptestFileCoverage extends vscode.FileCoverage {
    constructor(
        uri: vscode.Uri,
        readonly lines: Map<number, number>,
    ) {
        const covered = [...lines.values()].filter((count) => count > 0).length;
        super(uri, new vscode.TestCoverageCount(covered, lines.size));
    }

    /** Returns the per-line coverage VS Code shows in the editor. */
    details(): vscode.StatementCoverage[] {
        return [...this.lines].map(
            ([line, count]) => new vscode.StatementCoverage(count, new vscode.Position(line - 1, 0)),
        );
    }
}

/** A test file to run, and which of its tests (undefined for all of them). */
interface QueuedFile {
    file: vscode.TestItem;
    tests?: Set<vscode.TestItem>;
}

/** Runs tests by calling `sptest test --json`, one process per test file. */
export class TestRunner {
    /** The compiler diagnostics shown for each test file, so the next compile can clear them. */
    private readonly shownDiagnostics = new Map<string, vscode.Uri[]>();

    constructor(
        private readonly controller: vscode.TestController,
        private readonly tree: TestTree,
        private readonly diagnostics: vscode.DiagnosticCollection,
    ) {}

    async run(request: vscode.TestRunRequest, token: vscode.CancellationToken, coverage: boolean): Promise<void> {
        const queue = this.queue(request);
        const run = this.controller.createTestRun(request);
        const collector = new CoverageCollector();
        try {
            for (const queued of queue) {
                if (token.isCancellationRequested) {
                    break;
                }
                await this.runFile(run, queued, coverage, collector, token);
            }
            if (coverage) {
                for (const [file, lines] of collector.entries()) {
                    run.addCoverage(new SptestFileCoverage(vscode.Uri.file(file), lines));
                }
            }
        } finally {
            run.end();
        }
    }

    /** Works out which files and tests request asks for. */
    private queue(request: vscode.TestRunRequest): QueuedFile[] {
        const excluded = new Set(request.exclude ?? []);
        const byFile = new Map<string, QueuedFile>();
        const roots: vscode.TestItem[] = [];
        if (request.include === undefined) {
            this.controller.items.forEach((item) => roots.push(item));
        } else {
            roots.push(...request.include);
        }
        for (const item of roots) {
            if (excluded.has(item)) {
                continue;
            }
            if (item.parent === undefined) {
                const tests: vscode.TestItem[] = [];
                item.children.forEach((child) => tests.push(child));
                const kept = tests.filter((test) => !excluded.has(test));
                byFile.set(item.id, { file: item, tests: kept.length === tests.length ? undefined : new Set(kept) });
                continue;
            }
            const queued = byFile.get(item.parent.id) ?? { file: item.parent, tests: new Set() };
            queued.tests?.add(item);
            byFile.set(item.parent.id, queued);
        }
        return [...byFile.values()];
    }

    private runFile(
        run: vscode.TestRun,
        queued: QueuedFile,
        coverage: boolean,
        collector: CoverageCollector,
        token: vscode.CancellationToken,
    ): Promise<void> {
        const uri = queued.file.uri!;
        const config = vscode.workspace.getConfiguration('sptest', uri);
        const binary = config.get<string>('path') || 'sptest';
        const args = testArgs({
            file: uri.fsPath,
            tests: queued.tests === undefined ? undefined : [...queued.tests].map((test) => test.label),
            coverage,
            extraArgs: config.get<string[]>('args') ?? [],
        });
        const cwd = vscode.workspace.getWorkspaceFolder(uri)?.uri.fsPath ?? path.dirname(uri.fsPath);

        const pending = new Set<vscode.TestItem>();
        if (queued.tests === undefined) {
            queued.file.children.forEach((child) => pending.add(child));
        } else {
            queued.tests.forEach((test) => pending.add(test));
        }
        pending.forEach((test) => run.enqueued(test));
        run.appendOutput(
            `> ${binary} ${args.map((arg) => (/\s/.test(arg) ? JSON.stringify(arg) : arg)).join(' ')}\r\n`,
        );

        return new Promise((resolve) => {
            const child = spawn(binary, args, { cwd, windowsHide: true });
            const cancel = token.onCancellationRequested(() => child.kill());
            const stdout = new LineSplitter();
            let stderr = '';
            let tests = this.tree.testsByName(queued.file);

            const handle = (line: string) => {
                const event = parseEvent(line);
                if (event === undefined) {
                    if (line.trim() !== '') {
                        run.appendOutput(line + '\r\n');
                    }
                    return;
                }
                tests = this.handle(run, event, queued, tests, pending, collector);
            };

            child.stdout.setEncoding('utf8');
            child.stdout.on('data', (chunk: string) => stdout.push(chunk).forEach(handle));
            child.stderr.setEncoding('utf8');
            child.stderr.on('data', (chunk: string) => {
                stderr += chunk;
                run.appendOutput(chunk.replace(/\r?\n/g, '\r\n'));
            });

            let finished = false;
            const finish = (message?: string) => {
                if (finished) {
                    return;
                }
                finished = true;
                cancel.dispose();
                stdout.flush().forEach(handle);
                if (token.isCancellationRequested) {
                    pending.forEach((test) => run.skipped(test));
                } else if (pending.size > 0) {
                    const text = message ?? (stderr.trim() || 'sptest ended without reporting this test.');
                    pending.forEach((test) => run.errored(test, new vscode.TestMessage(text)));
                }
                resolve();
            };
            child.on('error', (err: NodeJS.ErrnoException) => {
                if (err.code === 'ENOENT') {
                    void this.showNotFound(binary);
                    finish(`Could not run sptest: "${binary}" was not found. Set sptest.path or put sptest on PATH.`);
                    return;
                }
                finish(`Could not run sptest: ${err.message}`);
            });
            child.on('close', () => finish());
        });
    }

    /** Applies one event to the run and returns the file's tests by name, which a compiled event can add to. */
    private handle(
        run: vscode.TestRun,
        event: SptestEvent,
        queued: QueuedFile,
        tests: Map<string, vscode.TestItem>,
        pending: Set<vscode.TestItem>,
        collector: CoverageCollector,
    ): Map<string, vscode.TestItem> {
        const file = queued.file;
        const test = event.test === undefined ? undefined : tests.get(event.test);
        switch (event.action) {
            case 'compiled': {
                this.clearDiagnostics(file);
                const compiled = new Set(event.tests ?? []);
                const all = this.tree.addCompiledTests(file, [...compiled]);
                for (const item of pending) {
                    if (!compiled.has(item.label)) {
                        pending.delete(item);
                        run.errored(
                            item,
                            new vscode.TestMessage(`Compiling the file found no public function ${item.label}.`),
                        );
                    }
                }
                if (queued.tests === undefined) {
                    // The whole file was asked for, so tests only compiling found run too.
                    for (const name of compiled) {
                        const added = all.get(name);
                        if (added !== undefined && !pending.has(added)) {
                            pending.add(added);
                            run.enqueued(added);
                        }
                    }
                }
                return all;
            }
            case 'compile-fail': {
                const first = this.showDiagnostics(file, event.diagnostics ?? []);
                const message = new vscode.TestMessage(
                    first?.message ?? event.message ?? 'The test file did not compile.',
                );
                if (first !== undefined) {
                    message.location = new vscode.Location(
                        vscode.Uri.file(first.file),
                        this.position(first.line, first.column),
                    );
                }
                run.appendOutput((event.message ?? '').replace(/\r?\n/g, '\r\n') + '\r\n');
                pending.forEach((item) => run.errored(item, message));
                pending.clear();
                break;
            }
            case 'run':
                if (test !== undefined) {
                    run.started(test);
                }
                break;
            case 'result':
                if (test !== undefined) {
                    pending.delete(test);
                    this.report(run, event, test, file);
                }
                break;
            case 'coverage':
                collector.add(event.coverage);
                break;
            case 'error':
                run.appendOutput(`${event.message ?? ''}\r\n`);
                pending.forEach((item) => run.errored(item, new vscode.TestMessage(event.message ?? 'sptest failed.')));
                pending.clear();
                break;
        }
        return tests;
    }

    /** Reports the result event of test to the run. */
    private report(run: vscode.TestRun, event: SptestEvent, test: vscode.TestItem, file: vscode.TestItem): void {
        const duration = event.elapsed === undefined ? undefined : event.elapsed * 1000;
        for (const warning of event.warnings ?? []) {
            run.appendOutput(`WARN ${test.label}: ${warning}\r\n`, this.testLocation(test), test);
        }
        switch (event.status) {
            case 'passed':
                run.passed(test, duration);
                break;
            case 'skipped':
                run.appendOutput(`SKIP ${test.label}: ${event.message ?? ''}\r\n`, this.testLocation(test), test);
                run.skipped(test);
                break;
            default: {
                const message = new vscode.TestMessage(event.message ?? 'The test failed.');
                const frame = this.failingFrame(event.stack ?? [], file.uri!.fsPath);
                message.location =
                    frame !== undefined
                        ? new vscode.Location(vscode.Uri.file(frame.file!), this.position(frame.line!))
                        : this.testLocation(test);
                message.stackTrace = (event.stack ?? []).map(
                    (entry) =>
                        new vscode.TestMessageStackFrame(
                            entry.function,
                            entry.file === undefined ? undefined : vscode.Uri.file(entry.file),
                            entry.line === undefined ? undefined : this.position(entry.line),
                        ),
                );
                run.failed(test, message, duration);
            }
        }
    }

    /** Returns the frame to point a failure at: the innermost one in the test file, else the innermost one with a line. */
    private failingFrame(stack: readonly StackFrame[], testFile: string): StackFrame | undefined {
        const located = stack.filter((frame) => frame.file !== undefined && frame.line !== undefined);
        return located.find((frame) => this.samePath(frame.file!, testFile)) ?? located[0];
    }

    private testLocation(test: vscode.TestItem): vscode.Location | undefined {
        return test.uri === undefined
            ? undefined
            : new vscode.Location(test.uri, test.range ?? new vscode.Position(0, 0));
    }

    /** Shows diagnostics in the Problems panel for file and returns the first error, else the first diagnostic. */
    private showDiagnostics(file: vscode.TestItem, diagnostics: readonly Diagnostic[]): Diagnostic | undefined {
        this.clearDiagnostics(file);
        const byUri = new Map<string, { uri: vscode.Uri; items: vscode.Diagnostic[] }>();
        for (const diagnostic of diagnostics) {
            const uri = vscode.Uri.file(diagnostic.file);
            const entry = byUri.get(uri.toString()) ?? { uri, items: [] };
            const start = this.position(diagnostic.line, diagnostic.column);
            const end = new vscode.Position((diagnostic.endLine ?? diagnostic.line) - 1, Number.MAX_SAFE_INTEGER);
            const item = new vscode.Diagnostic(
                new vscode.Range(start, diagnostic.column === undefined ? end : start.translate(0, 1)),
                diagnostic.message,
                diagnostic.severity === 'warning' ? vscode.DiagnosticSeverity.Warning : vscode.DiagnosticSeverity.Error,
            );
            item.source = 'spcomp';
            item.code = diagnostic.code;
            entry.items.push(item);
            byUri.set(uri.toString(), entry);
        }
        for (const { uri, items } of byUri.values()) {
            this.diagnostics.set(uri, [...(this.diagnostics.get(uri) ?? []), ...items]);
        }
        this.shownDiagnostics.set(
            file.id,
            [...byUri.values()].map((entry) => entry.uri),
        );
        return diagnostics.find((diagnostic) => diagnostic.severity === 'error') ?? diagnostics[0];
    }

    private clearDiagnostics(file: vscode.TestItem): void {
        for (const uri of this.shownDiagnostics.get(file.id) ?? []) {
            this.diagnostics.delete(uri);
        }
        this.shownDiagnostics.delete(file.id);
    }

    /** Turns a 1-based line and column into a position. */
    private position(line: number, column?: number): vscode.Position {
        return new vscode.Position(Math.max(line - 1, 0), Math.max((column ?? 1) - 1, 0));
    }

    private samePath(a: string, b: string): boolean {
        const left = path.normalize(a);
        const right = path.normalize(b);
        return process.platform === 'win32' ? left.toLowerCase() === right.toLowerCase() : left === right;
    }

    private notFoundShown = false;

    private async showNotFound(binary: string): Promise<void> {
        if (this.notFoundShown) {
            return;
        }
        this.notFoundShown = true;
        const choice = await vscode.window.showErrorMessage(
            `sptest was not found ("${binary}"). Install it with "go install github.com/ampersoftware/sptest/cmd/sptest@latest" or set sptest.path.`,
            'Open Settings',
            'Download',
        );
        this.notFoundShown = false;
        if (choice === 'Open Settings') {
            await vscode.commands.executeCommand('workbench.action.openSettings', 'sptest.path');
        } else if (choice === 'Download') {
            await vscode.env.openExternal(vscode.Uri.parse('https://github.com/ampersoftware/sptest/releases'));
        }
    }
}
