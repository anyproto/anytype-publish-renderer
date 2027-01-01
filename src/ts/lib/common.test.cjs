const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const { test } = require('node:test');
const assert = require('node:assert/strict');
const { runInNewContext } = require('node:vm');
const ts = require('typescript');
const katex = require('katex');

const compiled = ts.transpileModule(readFileSync(join(__dirname, 'common.ts'), 'utf8'), {
	compilerOptions: { module: ts.ModuleKind.CommonJS },
}).outputText;
const exportsObject = {};
runInNewContext(compiled, { exports: exportsObject, require });
const common = exportsObject.default;

test('LaTeX keeps ordinary links but denies disallowed URL schemes', () => {
	const render = (url) => katex.renderToString(`\\href{${url}}{fixture}`, {
		trust: (context) => common.isTrustedLatexUrl(context),
		throwOnError: false,
	});
	assert.match(render('https://example.org/'), /href="https:\/\/example\.org\/"/);
	assert.match(render('mailto:fixture@example.org'), /href="mailto:fixture@example\.org"/);
	assert.doesNotMatch(render('data:text/plain,fixture'), /href="data:/);
	assert.doesNotMatch(render('file:///fixture'), /href="file:/);
});
