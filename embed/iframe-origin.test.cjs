const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const assert = require('node:assert/strict');
const { test } = require('node:test');
const { runInNewContext } = require('node:vm');

test('iframe accepts messages only from its same-origin parent', () => {
	const html = readFileSync(join(__dirname, 'iframe.html'), 'utf8');
	// Evaluate the actual early-return condition from the inline message handler.
	const guard = html.match(/const oe = e\.originalEvent;\s*if \(([^\n]+)\) \{/);
	assert.ok(guard, 'message handler must validate before reading message data');
	const parent = {};
	const origin = 'https://publish.example.org';
	const rejects = (messageOrigin, source) => runInNewContext(guard[1], {
		oe: { origin: messageOrigin, source },
		window: { parent },
		location: { origin },
	});
	assert.equal(rejects(origin, parent), false);
	assert.equal(rejects('https://publish.example.org.other.example', parent), true);
	assert.equal(rejects('http://publish.example.org', parent), true);
	assert.equal(rejects('https://publish.example.org:8443', parent), true);
	assert.equal(rejects(origin, {}), true);
});
