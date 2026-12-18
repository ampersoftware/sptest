/** A Test_ function found in the text of a test file. */
export interface FoundTest {
    name: string;
    /** 0-based line of the name. */
    line: number;
    /** 0-based column where the name starts. */
    column: number;
}

/** The suffix that ends the name of every file `sptest test` runs. */
export const testFileSuffix = '_test.sp';

const testFunction = /^([ \t]*public[ \t]+(?:[A-Za-z_][\w:]*[ \t]+)?)(Test_\w+)[ \t]*\(/gm;

/** Reports whether path names a test file. */
export function isTestFile(path: string): boolean {
    return path.endsWith(testFileSuffix);
}

/**
 * Finds the Test_ functions a test file declares, the way sptest would after
 * compiling it: public functions whose name starts with Test_. Functions in
 * comments and strings are left out. This reads the text alone, so it works
 * on unsaved edits; compiling the file stays the final word.
 */
export function findTests(text: string): FoundTest[] {
    const code = blankCommentsAndStrings(text);
    const lineStarts = [0];
    for (let i = 0; i < code.length; i++) {
        if (code[i] === '\n') {
            lineStarts.push(i + 1);
        }
    }
    const tests: FoundTest[] = [];
    const seen = new Set<string>();
    for (const match of code.matchAll(testFunction)) {
        const name = match[2];
        if (seen.has(name)) {
            continue;
        }
        seen.add(name);
        const offset = match.index + match[1].length;
        let line = lineStarts.length - 1;
        while (lineStarts[line] > offset) {
            line--;
        }
        tests.push({ name, line, column: offset - lineStarts[line] });
    }
    return tests;
}

/**
 * Returns text with comments, string literals and character literals turned
 * into spaces, keeping every newline and so every position.
 */
export function blankCommentsAndStrings(text: string): string {
    const out = text.split('');
    const blank = (from: number, to: number) => {
        for (let i = from; i < to; i++) {
            if (out[i] !== '\n' && out[i] !== '\r') {
                out[i] = ' ';
            }
        }
    };
    let i = 0;
    while (i < text.length) {
        const c = text[i];
        const next = text[i + 1];
        if (c === '/' && next === '/') {
            const end = text.indexOf('\n', i);
            const stop = end === -1 ? text.length : end;
            blank(i, stop);
            i = stop;
        } else if (c === '/' && next === '*') {
            const end = text.indexOf('*/', i + 2);
            const stop = end === -1 ? text.length : end + 2;
            blank(i, stop);
            i = stop;
        } else if (c === '"' || c === "'") {
            let j = i + 1;
            while (j < text.length && text[j] !== c && text[j] !== '\n') {
                j += text[j] === '\\' ? 2 : 1;
            }
            const stop = Math.min(j + 1, text.length);
            blank(i, stop);
            i = stop;
        } else {
            i++;
        }
    }
    return out.join('');
}
