import { strict as assert } from 'node:assert';
import { describe, it } from 'node:test';

import { blankCommentsAndStrings, findTests, isTestFile } from '../src/discovery';

describe('findTests', () => {
    it('finds public Test_ functions with their position', () => {
        const text = '#include <sptest>\n\npublic void Test_Spawns()\n{\n}\n  public void Test_Second() {}\n';

        assert.deepEqual(findTests(text), [
            { name: 'Test_Spawns', line: 2, column: 12 },
            { name: 'Test_Second', line: 5, column: 14 },
        ]);
    });

    it('accepts any return type, or none', () => {
        const text = 'public Action Test_A() {}\npublic Test_B() {}\npublic any:Test_C() {}\n';

        assert.deepEqual(
            findTests(text).map((test) => test.name),
            ['Test_A', 'Test_B'],
        );
    });

    it('leaves out functions that are not public tests', () => {
        const text = 'void Test_Helper() {}\npublic void OnPluginStart() {}\nstock void Test_Stock() {}\n';

        assert.deepEqual(findTests(text), []);
    });

    it('leaves out tests in comments and strings', () => {
        const text = [
            '// public void Test_Commented() {}',
            '/*',
            'public void Test_InBlock() {}',
            '*/',
            'char s[] = "public void Test_InString() {}";',
            'public void Test_Real() {}',
        ].join('\n');

        assert.deepEqual(findTests(text), [{ name: 'Test_Real', line: 5, column: 12 }]);
    });

    it('reports a test declared twice once', () => {
        assert.equal(findTests('public void Test_A();\npublic void Test_A() {}\n').length, 1);
    });

    it('handles Windows line endings', () => {
        assert.deepEqual(findTests('#include <sptest>\r\npublic void Test_A() {}\r\n'), [
            { name: 'Test_A', line: 1, column: 12 },
        ]);
    });
});

describe('blankCommentsAndStrings', () => {
    it('keeps every position and newline', () => {
        const text = 'a // b\n"c\\"d" /* e\nf */ g';

        const blanked = blankCommentsAndStrings(text);

        assert.equal(blanked.length, text.length);
        assert.equal(blanked, 'a     \n' + ' '.repeat(11) + '\n     g');
    });
});

describe('isTestFile', () => {
    it('matches names ending in _test.sp', () => {
        assert.equal(isTestFile('/x/plugin_test.sp'), true);
        assert.equal(isTestFile('/x/plugin.sp'), false);
        assert.equal(isTestFile('/x/plugin_test.inc'), false);
    });
});
