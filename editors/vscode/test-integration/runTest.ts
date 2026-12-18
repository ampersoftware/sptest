import { execFileSync } from 'node:child_process';
import * as path from 'node:path';

import { runTests } from '@vscode/test-electron';

/**
 * Builds sptest from this repository, then starts VS Code with the extension
 * loaded on the fixture workspace and runs suite.ts inside it. VSCODE_VERSION
 * picks the VS Code to run (default: the oldest the extension supports).
 */
async function main(): Promise<void> {
    const extensionDevelopmentPath = path.resolve(__dirname, '../..');
    const repository = path.resolve(extensionDevelopmentPath, '../..');
    const binary = path.join(extensionDevelopmentPath, 'out', process.platform === 'win32' ? 'sptest.exe' : 'sptest');
    execFileSync('go', ['build', '-o', binary, './cmd/sptest'], { cwd: repository, stdio: 'inherit' });

    await runTests({
        version: process.env.VSCODE_VERSION ?? '1.93.0',
        extensionDevelopmentPath,
        extensionTestsPath: path.resolve(__dirname, 'suite'),
        launchArgs: [path.resolve(extensionDevelopmentPath, 'test-integration', 'fixture'), '--disable-extensions'],
        extensionTestsEnv: { SPTEST_PATH: binary },
    });
}

main().catch((err: unknown) => {
    console.error(err);
    process.exit(1);
});
