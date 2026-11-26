// Runs the ORIGINAL character-entities 2.0.2 and decode-named-character-reference 1.3.0 against
// parity/entities/cases.json and prints what they do, as JSON.
//
// Run: node parity/oracle_entities.cjs <root> parity/entities/cases.json > parity/entities/expected.json
//
// <root> holds a node_modules layout of the original tarballs. Treat the tarballs as untrusted data: extract each into
// its own new, empty directory and run nothing from them except through this oracle:
//   for p in character-entities-2.0.2 decode-named-character-reference-1.3.0; do
//     mkdir -p <root>/node_modules/${p%-*} && tar -xzf $p.tgz --strip-components=1 -C <root>/node_modules/${p%-*}
//   done
// (GNU tar on Windows needs --force-local for paths like C:/...). The packages are ES modules, loaded by name from
// <root> (require of an ES module, as Node v22.12 and later allow), so their "exports" maps apply as they would in an
// application: decode-named-character-reference resolves to index.js, its build for every condition but "browser"
// (index.dom.js, which needs a DOM and is not ported); the script checks that, and the versions.
//
// Recorded: the characterEntities object (every name in key order, with its value); decodeNamedCharacterReference of
// every name and of the cases' extra strings; and the cases' program, which changes the object, decodes some strings
// and puts the object back as it was (the script checks that it is).
//
// Recorded with Node v25.9.0 on win32-x64; nothing in the recording depends on the machine.
'use strict';
const fs = require('fs');
const path = require('path');
const { createRequire } = require('module');

const PACKAGES = { 'character-entities': '2.0.2', 'decode-named-character-reference': '1.3.0' };

const [rootArg, casesPath] = process.argv.slice(2);
if (!rootArg || !casesPath) throw new Error('usage: node parity/oracle_entities.cjs <root> <cases.json>');
const root = path.resolve(rootArg);
const cases = JSON.parse(fs.readFileSync(path.resolve(casesPath), 'utf8'));
const req = createRequire(path.join(root, 'package.json'));

const entry = {};
for (const [name, want] of Object.entries(PACKAGES)) {
  const dir = path.join(root, 'node_modules', name);
  const found = JSON.parse(fs.readFileSync(path.join(dir, 'package.json'), 'utf8')).version;
  if (found !== want) throw new Error('expected ' + name + ' ' + want + ', found ' + found);
  entry[name] = path.relative(dir, req.resolve(name)).split(path.sep).join('/');
  if (entry[name] !== 'index.js') throw new Error(name + ' was loaded from ' + entry[name]);
}

const entities = req('character-entities');
const decode = req('decode-named-character-reference');
const exportsOf = mod => Object.keys(mod).map(k => [k, typeof mod[k]]);
const table = entities.characterEntities;
const snapshot = () => JSON.stringify(Object.getOwnPropertyNames(table).map(k => [k, table[k]]));
const before = snapshot();

const result = v => {
  if (v !== false && typeof v !== 'string') throw new Error('unexpected result ' + String(v));
  return v;
};
const names = Object.keys(table);
const out = {
  recordedWith: { node: process.version },
  packages: PACKAGES,
  entries: entry,
  exports: { 'character-entities': exportsOf(entities), 'decode-named-character-reference': exportsOf(decode) },
  characterEntities: names.map(k => [k, table[k]]),
  decodeNames: names.map(k => result(decode.decodeNamedCharacterReference(k))),
  decodeExtra: cases.extra.map(s => [s, result(decode.decodeNamedCharacterReference(s))]),
};

// The program: change the object, decode, put it back.
const saved = new Map();
for (const step of cases.program.steps) {
  if (!saved.has(step.name)) {
    saved.set(step.name, Object.getOwnPropertyDescriptor(table, step.name));
  }
  if (step.op === 'set') table[step.name] = step.value;
  else if (step.op === 'define') {
    Object.defineProperty(table, step.name, { value: step.value, writable: true, enumerable: true, configurable: true });
  } else if (step.op === 'delete') delete table[step.name];
  else throw new Error('unknown op ' + step.op);
}
out.program = cases.program.decode.map(s => [s, result(decode.decodeNamedCharacterReference(s))]);
for (const [name, desc] of saved) {
  delete table[name];
  if (desc) Object.defineProperty(table, name, desc);
}
// Put back in the original key order too (a deleted name that is redefined goes to the end otherwise).
const order = JSON.parse(before).map(([k]) => k);
const values = Object.fromEntries(JSON.parse(before));
for (const k of order) delete table[k];
for (const k of order) table[k] = values[k];
if (snapshot() !== before) throw new Error('the program did not put characterEntities back');

process.stdout.write(JSON.stringify(out, null, 1) + '\n');
