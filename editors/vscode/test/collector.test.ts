import { strict as assert } from 'node:assert';
import { describe, it } from 'node:test';

import { CoverageCollector } from '../src/collector';

describe('CoverageCollector', () => {
    it('sums the counts of a file covered by several runs, in line order', () => {
        const collector = new CoverageCollector();

        collector.add([{ path: '/plugin.sp', lines: { '7': 1, '3': 0 } }]);
        collector.add([
            { path: '/plugin.sp', lines: { '3': 2, '5': 0 } },
            { path: '/other.sp', lines: { '1': 4 } },
        ]);
        collector.add(undefined);

        assert.deepEqual(collector.entries(), [
            [
                '/plugin.sp',
                new Map([
                    [3, 2],
                    [5, 0],
                    [7, 1],
                ]),
            ],
            ['/other.sp', new Map([[1, 4]])],
        ]);
    });
});
