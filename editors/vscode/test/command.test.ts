import { strict as assert } from 'node:assert';
import { describe, it } from 'node:test';

import { runPattern, testArgs } from '../src/command';

describe('testArgs', () => {
    it('runs a whole file with JSON output', () => {
        assert.deepEqual(testArgs({ file: '/p_test.sp', coverage: false, extraArgs: [] }), [
            'test',
            '--json',
            '/p_test.sp',
        ]);
    });

    it('adds the extra arguments, coverage and the tests to run', () => {
        const args = testArgs({
            file: '/p_test.sp',
            tests: ['Test_A', 'Test_B'],
            coverage: true,
            extraArgs: ['--sm', '1.12'],
        });

        assert.deepEqual(args, [
            'test',
            '--json',
            '--sm',
            '1.12',
            '--coverage',
            '--run',
            '^(?:Test_A|Test_B)$',
            '/p_test.sp',
        ]);
    });
});

describe('runPattern', () => {
    it('matches exactly the names given', () => {
        const pattern = new RegExp(runPattern(['Test_Spawns']));

        assert.equal(pattern.test('Test_Spawns'), true);
        assert.equal(pattern.test('Test_SpawnsTwice'), false);
    });

    it('escapes characters that mean something in a regular expression', () => {
        assert.equal(runPattern(['a.b', 'c|d']), '^(?:a\\.b|c\\|d)$');
    });
});
