import { strict as assert } from 'node:assert';
import { describe, it } from 'node:test';

import { LineSplitter, parseEvent } from '../src/events';

describe('parseEvent', () => {
    it('reads an event line', () => {
        const event = parseEvent(
            '{"action":"result","file":"/p_test.sp","test":"Test_A","status":"passed","elapsed":0.01}\n',
        );

        assert.deepEqual(event, {
            action: 'result',
            file: '/p_test.sp',
            test: 'Test_A',
            status: 'passed',
            elapsed: 0.01,
        });
    });

    it('returns undefined for lines that are not events', () => {
        assert.equal(parseEvent(''), undefined);
        assert.equal(parseEvent('Compiling plugin_test.sp'), undefined);
        assert.equal(parseEvent('{"no":"action"}'), undefined);
        assert.equal(parseEvent('{broken'), undefined);
    });
});

describe('LineSplitter', () => {
    it('returns lines as they complete across chunks', () => {
        const splitter = new LineSplitter();

        assert.deepEqual(splitter.push('{"a":'), []);
        assert.deepEqual(splitter.push('1}\r\n{"b"'), ['{"a":1}']);
        assert.deepEqual(splitter.push(':2}\n'), ['{"b":2}']);
        assert.deepEqual(splitter.flush(), []);
    });

    it('flushes a last line without a newline', () => {
        const splitter = new LineSplitter();
        splitter.push('tail');

        assert.deepEqual(splitter.flush(), ['tail']);
        assert.deepEqual(splitter.flush(), []);
    });
});
