import { strict as assert } from 'node:assert';
import * as path from 'node:path';

import * as vscode from 'vscode';

import type { ExtensionApi } from '../src/extension';

/** What a test run reported, by test id. */
interface Recorded {
    states: Map<string, string>;
    messages: Map<string, vscode.TestMessage>;
    coverage: vscode.FileCoverage[];
}

/** Runs inside VS Code: runs the fixture workspace's tests and checks what the extension reported. */
export async function run(): Promise<void> {
    await vscode.workspace
        .getConfiguration('sptest')
        .update('path', process.env.SPTEST_PATH, vscode.ConfigurationTarget.Global);
    const extension = vscode.extensions.getExtension<ExtensionApi>('ampersoftware.sptest');
    assert.ok(extension, 'the extension is installed');
    const api = await extension.activate();
    await api.controller.resolveHandler?.(undefined);

    const files: string[] = [];
    api.controller.items.forEach((item) => files.push(item.label));
    assert.deepEqual(files.sort(), ['scripting/broken_test.sp', 'scripting/plugin_test.sp']);

    const recorded = record(api.controller);
    await api.runner.run(new vscode.TestRunRequest(), new vscode.CancellationTokenSource().token, true);

    const fixture = vscode.workspace.workspaceFolders![0].uri.fsPath;
    const testFile = vscode.Uri.file(path.join(fixture, 'scripting', 'plugin_test.sp'));
    const brokenFile = vscode.Uri.file(path.join(fixture, 'scripting', 'broken_test.sp'));
    const id = (file: vscode.Uri, name: string) => `${file.toString()}::${name}`;

    assert.equal(recorded.states.get(id(testFile, 'Test_Small')), 'passed');
    assert.equal(recorded.states.get(id(testFile, 'Test_Skips')), 'skipped');
    assert.equal(recorded.states.get(id(testFile, 'Test_Fails')), 'failed');
    const failure = recorded.messages.get(id(testFile, 'Test_Fails'))!;
    assert.match(String(failure.message), /classify: expected 2, got 1/);
    assert.equal(failure.location?.range.start.line, 10, 'the failure points at the assertion');

    assert.equal(recorded.states.get(id(brokenFile, 'Test_Broken')), 'errored');
    const problems = vscode.languages.getDiagnostics(brokenFile);
    assert.equal(problems.length, 1);
    assert.match(problems[0].message, /undefined symbol "Undefined"/);
    assert.equal(problems[0].range.start.line, 4);

    assert.equal(recorded.coverage.length, 1, 'coverage of plugin.sp');
    assert.equal(path.basename(recorded.coverage[0].uri.fsPath), 'plugin.sp');
    // Lines 4 and 5, the branch the tests never take, are the ones missed.
    assert.deepEqual(
        [recorded.coverage[0].statementCoverage.covered, recorded.coverage[0].statementCoverage.total],
        [3, 5],
    );
}

/** Wraps the controller's test runs so the suite can see what the extension reported. */
function record(controller: vscode.TestController): Recorded {
    const recorded: Recorded = { states: new Map(), messages: new Map(), coverage: [] };
    const createTestRun = controller.createTestRun.bind(controller);
    controller.createTestRun = (...args) => {
        const run = createTestRun(...args);
        return new Proxy(run, {
            get(target, property, receiver) {
                const value = Reflect.get(target, property, receiver) as unknown;
                if (typeof value !== 'function') {
                    return value;
                }
                return (...callArgs: unknown[]) => {
                    const [first, second] = callArgs;
                    if (['passed', 'failed', 'errored', 'skipped'].includes(String(property))) {
                        const item = first as vscode.TestItem;
                        recorded.states.set(item.id, String(property));
                        const message = Array.isArray(second) ? second[0] : second;
                        if (message instanceof vscode.TestMessage) {
                            recorded.messages.set(item.id, message);
                        }
                    }
                    if (property === 'addCoverage') {
                        recorded.coverage.push(first as vscode.FileCoverage);
                    }
                    return (value as (...a: unknown[]) => unknown).apply(target, callArgs);
                };
            },
        });
    };
    return recorded;
}
