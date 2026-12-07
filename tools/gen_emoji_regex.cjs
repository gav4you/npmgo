// Generates pkgs/emoji-regex/regex.go from the ORIGINAL emoji-regex@8.0.0's index.js, read as text (nothing of the
// package is run): the source of its regular expression literal, and that expression written for Go's regexp with the
// same meaning.
//
// Run: node tools/gen_emoji_regex.cjs <root> > pkgs/emoji-regex/regex.go
//
// <root> holds a node_modules layout of the tarball (see parity/oracle_small_utils_1.cjs). Required as a module, this
// file gives the parser and the strings of the expression's language to tools/gen_small_utils_1_cases.cjs.
//
// The expression has no u flag: it matches UTF-16 code units, and writes each astral character as its two surrogates.
// The parser takes the subset the expression is written in (alternatives, (?: groups, classes of single units and
// ranges, the escapes \uXXXX, \xXX and \*, and the quantifier ?) and throws on anything else. It then checks, and throws
// unless it holds, that every surrogate of the expression is half of a pair: an atom of high surrogates (a unit or a
// class), not quantified, followed by an atom of low surrogates, not quantified; that no class mixes surrogates with
// other units, or high with low ones; that no atom has U+FFFD; and that the expression matches no empty string. Then
// each pair is one class of astral characters (the cross product of the two atoms' units), each other atom the same
// units as characters, the groups and alternatives in their order: on a string of characters (a Go string, or a
// JavaScript string without lone surrogates) it matches what the original matches, at the same places, and no match
// of it starts or ends inside a pair; Go's regexp, without backreferences or lookaround, picks among the alternatives as
// a backtracking engine does. A lone surrogate in a JavaScript string can be in no match (a high surrogate only with
// the low one after it, a low one only after a high one); a Go string cannot hold one, and its U+FFFD, which the
// expression does not have, is in no match either.
'use strict';
const fs = require('fs');
const path = require('path');

function readLiteral(root) {
  const src = fs.readFileSync(path.join(root, 'node_modules', 'emoji-regex', 'index.js'), 'utf8');
  const version = JSON.parse(fs.readFileSync(path.join(root, 'node_modules', 'emoji-regex', 'package.json'), 'utf8')).version;
  if (version !== '8.0.0') throw new Error('emoji-regex is ' + version + ', want 8.0.0');
  const m = /return \/(.*)\/(g?);\n/.exec(src);
  if (!m) throw new Error('no regular expression literal in index.js');
  return { source: m[1], flags: m[2] };
}

function parse(pat) {
  let i = 0;
  const peek = () => pat[i];
  function unit() {
    let c = pat[i++];
    if (c === '\\') {
      c = pat[i++];
      if (c === 'u' || c === 'x') {
        const n = c === 'u' ? 4 : 2;
        const h = pat.slice(i, i + n);
        i += n;
        if (!new RegExp('^[0-9A-Fa-f]{' + n + '}$').test(h)) throw new Error('bad escape at ' + i);
        return parseInt(h, 16);
      }
      if (c === '*') return 0x2a;
      throw new Error('escape \\' + c + ' at ' + i);
    }
    if ('()|[]?*+{}^$.\\'.includes(c)) throw new Error('unexpected ' + c + ' at ' + (i - 1));
    return c.charCodeAt(0);
  }
  function alt() {
    const alts = [seq()];
    while (peek() === '|') {
      i++;
      alts.push(seq());
    }
    return { t: 'alt', alts };
  }
  function seq() {
    const items = [];
    while (i < pat.length && peek() !== '|' && peek() !== ')') {
      let atom;
      if (peek() === '(') {
        if (pat.slice(i, i + 3) !== '(?:') throw new Error('a group that is not (?: at ' + i);
        i += 3;
        atom = { t: 'group', body: alt() };
        if (peek() !== ')') throw new Error('unclosed group at ' + i);
        i++;
      } else if (peek() === '[') {
        i++;
        if (peek() === '^') throw new Error('negated class at ' + i);
        const ranges = [];
        while (peek() !== ']') {
          if (i >= pat.length) throw new Error('unclosed class');
          const a = unit();
          let b = a;
          if (peek() === '-' && pat[i + 1] !== ']') {
            i++;
            b = unit();
          }
          if (b < a) throw new Error('bad range at ' + i);
          ranges.push([a, b]);
        }
        i++;
        atom = { t: 'units', ranges };
      } else {
        const u = unit();
        atom = { t: 'units', ranges: [[u, u]] };
      }
      let q = '';
      if (peek() === '?') {
        q = '?';
        i++;
        if (peek() === '?') throw new Error('lazy quantifier at ' + i);
      } else if ('*+{'.includes(peek())) {
        throw new Error('quantifier ' + peek() + ' at ' + i);
      }
      items.push({ atom, q });
    }
    return { t: 'seq', items };
  }
  const tree = alt();
  if (i !== pat.length) throw new Error('trailing text at ' + i);
  return tree;
}

function kindOf(ranges) {
  const kinds = new Set();
  for (const [a, b] of ranges) {
    if (a <= 0xfffd && 0xfffd <= b) throw new Error('U+FFFD in the expression');
    if (b < 0xd800 || a > 0xdfff) kinds.add('bmp');
    else if (a >= 0xd800 && b <= 0xdbff) kinds.add('high');
    else if (a >= 0xdc00 && b <= 0xdfff) kinds.add('low');
    else throw new Error('a range across surrogate kinds');
  }
  if (kinds.size !== 1) throw new Error('a class of mixed kinds: ' + [...kinds]);
  return [...kinds][0];
}

// pairs rewrites the tree: each high atom and the low atom after it become one atom of astral code points; every
// other atom keeps its units as code points.
function pairs(node) {
  if (node.t === 'alt') return { t: 'alt', alts: node.alts.map(pairs) };
  const out = [];
  const it = node.items;
  for (let k = 0; k < it.length; k++) {
    const { atom, q } = it[k];
    if (atom.t === 'group') {
      out.push({ atom: { t: 'group', body: pairs(atom.body) }, q });
      continue;
    }
    const kind = kindOf(atom.ranges);
    if (kind === 'low') throw new Error('a low surrogate that is not after a high one');
    if (kind === 'bmp') {
      out.push({ atom: { t: 'cps', ranges: atom.ranges }, q });
      continue;
    }
    const next = it[k + 1];
    if (q || !next || next.atom.t !== 'units' || next.q || kindOf(next.atom.ranges) !== 'low') {
      throw new Error('a high surrogate that is not half of a pair');
    }
    const cps = [];
    for (const [ha, hb] of atom.ranges) {
      for (let h = ha; h <= hb; h++) {
        for (const [la, lb] of next.atom.ranges) {
          const base = 0x10000 + (h - 0xd800) * 0x400 - 0xdc00;
          cps.push([base + la, base + lb]);
        }
      }
    }
    out.push({ atom: { t: 'cps', ranges: cps }, q: '' });
    k++;
  }
  return { t: 'seq', items: out };
}

function nullable(node) {
  if (node.t === 'alt') return node.alts.some(nullable);
  return node.items.every(({ atom, q }) => q === '?' || (atom.t === 'group' && nullable(atom.body)));
}

const hex = cp => '\\x{' + cp.toString(16).toUpperCase() + '}';

function goPattern(node) {
  if (node.t === 'alt') return node.alts.map(goPattern).join('|');
  return node.items.map(({ atom, q }) => {
    let s;
    if (atom.t === 'group') s = '(?:' + goPattern(atom.body) + ')';
    else if (atom.ranges.length === 1 && atom.ranges[0][0] === atom.ranges[0][1]) s = hex(atom.ranges[0][0]);
    else s = '[' + atom.ranges.map(([a, b]) => (a === b ? hex(a) : hex(a) + '-' + hex(b))).join('') + ']';
    return s + q;
  }).join('');
}

// language lists every string the expression matches whole (it has no repetition: the language is finite), in the
// order of the alternatives, as arrays of code points.
function language(node) {
  if (node.t === 'alt') return node.alts.flatMap(language);
  let acc = [[]];
  for (const { atom, q } of node.items) {
    let opts;
    if (atom.t === 'group') opts = language(atom.body);
    else {
      opts = [];
      for (const [a, b] of atom.ranges) for (let c = a; c <= b; c++) opts.push([c]);
    }
    if (q === '?') opts = [[], ...opts];
    const next = [];
    for (const x of acc) for (const y of opts) next.push(x.concat(y));
    acc = next;
  }
  return acc;
}

function compile(root) {
  const { source, flags } = readLiteral(root);
  const tree = pairs(parse(source));
  if (nullable(tree)) throw new Error('the expression matches the empty string');
  return { source, flags, tree, pattern: goPattern(tree) };
}

module.exports = { compile, language };

if (require.main === module) {
  const { source, flags, pattern } = compile(process.argv[2]);
  if (flags !== 'g') throw new Error('flags ' + flags);
  const goString = s => {
    if (s.includes('`')) throw new Error('a backquote in the expression');
    return '`' + s + '`';
  };
  process.stdout.write(`// Copyright Mathias Bynens <https://mathiasbynens.be/>. MIT License (see LICENSE).
// Code generated by tools/gen_emoji_regex.cjs from emoji-regex 8.0.0 (index.js). DO NOT EDIT.

package emojiregex

// Source is the source of the original's regular expression, as JavaScript gives it.
const Source = ${goString(source)}

// pattern is Source for Go's regexp: each pair of surrogates a class of astral characters, every other unit the same
// character (see tools/gen_emoji_regex.cjs).
const pattern = ${goString(pattern)}
`);
}
