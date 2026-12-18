import { execFile } from 'node:child_process';

import * as vscode from 'vscode';

import { SptestFileCoverage, TestRunner } from './runner';
import { TestTree } from './tree';

/** What activate returns, for the integration tests to drive the extension through. */
export interface ExtensionApi {
    controller: vscode.TestController;
    runner: TestRunner;
}

export function activate(context: vscode.ExtensionContext): ExtensionApi {
    const controller = vscode.tests.createTestController('sptest', 'sptest');
    const diagnostics = vscode.languages.createDiagnosticCollection('sptest');
    const tree = new TestTree(controller);
    const runner = new TestRunner(controller, tree, diagnostics);

    controller.createRunProfile(
        'Run',
        vscode.TestRunProfileKind.Run,
        (request, token) => runner.run(request, token, false),
        true,
    );
    const coverage = controller.createRunProfile(
        'Run with Coverage',
        vscode.TestRunProfileKind.Coverage,
        (request, token) => runner.run(request, token, true),
        true,
    );
    coverage.loadDetailedCoverage = async (_run, file) => (file instanceof SptestFileCoverage ? file.details() : []);

    context.subscriptions.push(
        controller,
        diagnostics,
        tree,
        vscode.commands.registerCommand('sptest.writeInclude', () => writeInclude()),
    );
    return { controller, runner };
}

export function deactivate(): void {}

/**
 * Runs `sptest includes` in a workspace folder, so that the SourcePawn
 * language extension can resolve #include <sptest> and the fakes the
 * workspace's plugins include.
 */
async function writeInclude(): Promise<void> {
    const folder =
        (vscode.workspace.workspaceFolders?.length ?? 0) > 1
            ? await vscode.window.showWorkspaceFolderPick({ placeHolder: 'Folder to write sptest.inc into' })
            : vscode.workspace.workspaceFolders?.[0];
    if (folder === undefined) {
        return;
    }
    const dir = await vscode.window.showInputBox({
        prompt: 'Directory for sptest.inc and the extension fakes, relative to the folder',
        value: 'scripting/include',
    });
    if (dir === undefined) {
        return;
    }
    const binary = vscode.workspace.getConfiguration('sptest', folder.uri).get<string>('path') || 'sptest';
    execFile(
        binary,
        ['includes', '--dir', dir],
        { cwd: folder.uri.fsPath, windowsHide: true },
        (err, _stdout, stderr) => {
            if (err !== null) {
                void vscode.window.showErrorMessage(`sptest includes failed: ${stderr.trim() || err.message}`);
                return;
            }
            void vscode.window.showInformationMessage(`Wrote sptest.inc into ${dir}.`);
        },
    );
}
