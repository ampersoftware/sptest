import * as vscode from 'vscode';

import { findTests, isTestFile } from './discovery';

/**
 * Keeps the Test Explorer's tree of test files and their Test_ functions in
 * step with the workspace: one top-level item per *_test.sp file, one child
 * per test. Tests are found by reading the files' text, including unsaved
 * edits, and topped up with what compiling a file reports.
 */
export class TestTree implements vscode.Disposable {
    private readonly disposables: vscode.Disposable[] = [];

    constructor(private readonly controller: vscode.TestController) {
        controller.resolveHandler = async (item) => {
            if (item === undefined) {
                await this.discoverWorkspace();
            } else {
                await this.refreshFromDisk(item.uri!);
            }
        };
        controller.refreshHandler = () => this.discoverWorkspace();

        const watcher = vscode.workspace.createFileSystemWatcher('**/*_test.sp');
        this.disposables.push(
            watcher,
            watcher.onDidCreate((uri) => this.refreshFromDisk(uri)),
            watcher.onDidChange((uri) => this.refreshFromDisk(uri)),
            watcher.onDidDelete((uri) => controller.items.delete(uri.toString())),
            vscode.workspace.onDidOpenTextDocument((document) => this.refreshFromDocument(document)),
            vscode.workspace.onDidChangeTextDocument((event) => this.refreshFromDocument(event.document)),
        );
        for (const document of vscode.workspace.textDocuments) {
            this.refreshFromDocument(document);
        }
    }

    /** Finds every test file in the workspace and the tests in each. */
    async discoverWorkspace(): Promise<void> {
        const found = new Set<string>();
        for (const folder of vscode.workspace.workspaceFolders ?? []) {
            const exclude = vscode.workspace.getConfiguration('sptest', folder.uri).get<string>('exclude');
            const uris = await vscode.workspace.findFiles(new vscode.RelativePattern(folder, '**/*_test.sp'), exclude);
            for (const uri of uris) {
                found.add(uri.toString());
                await this.refreshFromDisk(uri);
            }
        }
        this.controller.items.forEach((item) => {
            if (!found.has(item.id)) {
                this.controller.items.delete(item.id);
            }
        });
    }

    /** Returns the item of the test file at uri, creating it when there is none. */
    fileItem(uri: vscode.Uri): vscode.TestItem {
        const existing = this.controller.items.get(uri.toString());
        if (existing !== undefined) {
            return existing;
        }
        const item = this.controller.createTestItem(uri.toString(), vscode.workspace.asRelativePath(uri), uri);
        item.canResolveChildren = true;
        this.controller.items.add(item);
        return item;
    }

    /**
     * Adds the tests compiling file reported that reading its text did not
     * find, such as tests a macro declares, and returns the item of each test
     * by name.
     */
    addCompiledTests(file: vscode.TestItem, names: readonly string[]): Map<string, vscode.TestItem> {
        for (const name of names) {
            const id = this.testId(file, name);
            if (file.children.get(id) === undefined) {
                file.children.add(this.controller.createTestItem(id, name, file.uri));
            }
        }
        return this.testsByName(file);
    }

    /** Returns the items of file's tests by name. */
    testsByName(file: vscode.TestItem): Map<string, vscode.TestItem> {
        const tests = new Map<string, vscode.TestItem>();
        file.children.forEach((child) => tests.set(child.label, child));
        return tests;
    }

    private async refreshFromDisk(uri: vscode.Uri): Promise<void> {
        const open = vscode.workspace.textDocuments.find((document) => document.uri.toString() === uri.toString());
        if (open !== undefined) {
            this.refreshFromText(uri, open.getText());
            return;
        }
        try {
            const bytes = await vscode.workspace.fs.readFile(uri);
            this.refreshFromText(uri, new TextDecoder().decode(bytes));
        } catch {
            this.controller.items.delete(uri.toString());
        }
    }

    private refreshFromDocument(document: vscode.TextDocument): void {
        if (document.uri.scheme === 'file' && isTestFile(document.uri.fsPath)) {
            this.refreshFromText(document.uri, document.getText());
        }
    }

    private refreshFromText(uri: vscode.Uri, text: string): void {
        const file = this.fileItem(uri);
        const children = findTests(text).map((test) => {
            const item = this.controller.createTestItem(this.testId(file, test.name), test.name, uri);
            item.range = new vscode.Range(test.line, test.column, test.line, test.column + test.name.length);
            return item;
        });
        file.children.replace(children);
    }

    private testId(file: vscode.TestItem, name: string): string {
        return `${file.id}::${name}`;
    }

    dispose(): void {
        for (const disposable of this.disposables) {
            disposable.dispose();
        }
    }
}
