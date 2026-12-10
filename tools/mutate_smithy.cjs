// Mutation check of the parity and API tests of the smithy-1 batch: the ten @smithy ports (pkgs/smithy/...), and the
// internal packages they stand on and no other test guards (internal/nodebuf, internal/jsx, internal/nodeurl). It
// applies each deliberate change below, runs the tests of those packages and of internal/smithyspec under the default
// build and, when they pass, under the development one (-tags npmgo_development), and restores the file with
// `git checkout -- <file>`. Every mutation should make a test fail ("caught").
//
// Run from the repository root, on a clean tree (it refuses otherwise, since it restores files from git):
//   node tools/mutate_smithy.cjs [pattern]
// With an argument, only the mutations whose description matches that regular expression run. With the environment
// variable MUTATE_CHECK=1, it only checks that each change applies (its text is found), without running tests, and
// says so in its summary.
// It exits with status 1 when a mutation survives, does not apply, does not build, or ends the tests otherwise than
// by a test that fails.
//
// A mutation can make a loop endless. internal/smithyspec runs each case with a deadline and fails the test when a case
// does not return, so such a mutation is a failing test; each test run also has a timeout, and a watchdog that ends a
// test binary whose memory grows past 2 GB should run beside the tool. Neither counts as caught: a run that the timeout
// ends is "TIMEOUT", and one that ends without a failing test or a panic is "ENDED WITHOUT A FAILING TEST", both
// unexpected. A change that allocates inside an endless loop takes memory fast (in the review, one such change, not in
// this list, took 63 GB within minutes, beside a watchdog that had a fault then and ended nothing): when adding a
// change to a loop's condition or step, also run the tool under a memory limit that the system enforces (on Windows,
// a job object with a limit for each process).
//
// The changes in EQUIVALENT cannot be told from the original by any input of the Go API, and the tool applies them too
// and requires that each survives (so that the claim is checked, not only made):
//   - nodebuf's getEncodingOps switching on the name's length in bytes, not in UTF-16 units: the two differ only for a
//     name with a code point past U+007F, and no such name is an encoding (lower-casing gives ASCII only for U+212A,
//     KELVIN SIGN, which gives "k", a letter of no encoding name), so it is unknown under either switch;
//   - nodebuf's write limits (fromStringFast sizing a long string by byteLength, base64ByteLength's "=" and its
//     ratio, write cutting at the limit, nbytes' Base64DecodedSize): the limit is never below what the writers give
//     (UTF-8, UCS-2, latin1 and hex give their exact byteLength at most; base64 gives at most floor(3m/4) bytes for m
//     characters of the alphabet before the first "=", which base64ByteLength's floor(3n/4) bounds), and the decoded
//     size only steers which groups nbytes decodes fast, whose bytes the slow path gives alike. Node's limits decide
//     the size of the Buffer's own memory, which the model does not have: here a Buffer's buffer is as long as its
//     bytes (in Node a short string's is the 8 KiB pool, and a long string's is its byteLength, which is more than its
//     bytes when the write stops early; see PROGRESS's limits);
//   - nodeurl's IPv4 number parser reading the upper-case hexadecimal digits as 0: the host parser lower-cases a
//     domain before it parses its numbers (the URL Standard's domain to ASCII), so the parser never meets "A" to "F"
//     (nor "0X"); the branch is the standard's, kept for the transcription;
//   - nodeurl's userinfo percent-encode set without "^": the set holds the path percent-encode set, which has "^"
//     already (the standard lists it in both);
//   - util-buffer-from's FromString giving Buffer.from its encoding even when falsy: Node's fromString takes a falsy
//     encoding as utf8 itself (`!encoding ||`), which is what Buffer.from(input) gives;
//   - util-utf8's FromUtf8 viewing from offset 0: the Buffer nodebuf.FromString gives always has a buffer of its own at
//     offset 0 (Node's pool is not modelled), so its byteOffset is 0.
'use strict';
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const root = process.cwd();
const status = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
if (status.status !== 0) throw new Error('git status failed: ' + status.stderr);
if (status.stdout.trim() !== '') throw new Error('the working tree is not clean: commit or set aside your changes first');

const NB = 'internal/nodebuf/buffer.go';
const NC = 'internal/nodebuf/codecs.go';
const NU = 'internal/nodebuf/units.go';
const JX = 'internal/jsx/jsx.go';
const UR = 'internal/nodeurl/url.go';
const IAB = 'pkgs/smithy/is-array-buffer/isarraybuffer.go';
const BF = 'pkgs/smithy/util-buffer-from/bufferfrom.go';
const U8 = 'pkgs/smithy/util-utf8/utf8.go';
const U8B = 'pkgs/smithy/util-utf8/browser/browser.go';
const B64 = 'pkgs/smithy/util-base64/base64.go';
const B64B = 'pkgs/smithy/util-base64/browser/browser.go';
const TY = 'pkgs/smithy/types/types.go';
const TC = 'pkgs/smithy/types/checksum.go';
const MW = 'pkgs/smithy/util-middleware/middleware.go';
const PE = 'pkgs/smithy/property-provider/errors.go';
const PP = 'pkgs/smithy/property-provider/providers.go';
const HF = 'pkgs/smithy/protocol-http/fields.go';
const HH = 'pkgs/smithy/protocol-http/http.go';
const QS = 'pkgs/smithy/querystring-parser/querystring.go';
const UP = 'pkgs/smithy/url-parser/urlparser.go';
const PACKAGES = ['./internal/nodebuf/', './internal/jsx/', './internal/nodeurl/', './internal/smithyspec/', './pkgs/smithy/...'];

// [description, file, text, replacement, text, replacement...]: each text is replaced (its first occurrence), in
// order.
const MUTATIONS = [
  // internal/nodebuf: lib/buffer.js
  ['getEncodingOps: ucs2 is utf8', NB, 'return encUCS2, true', 'return encUTF8, true'],
  ['getEncodingOps: HEX not lower-cased', NB, 'if name == "hex" || lower() == "hex" {', 'if name == "hex" {'],
  ['getEncodingOps: no binary', NB, 'if name == "latin1" || name == "binary" {', 'if name == "latin1" {', 'if name == "latin1" || name == "binary" {', 'if name == "latin1" {'],
  ['getEncodingOps: base64url is base64', NB, 'return encBase64URL, true', 'return encBase64, true'],
  ['FromString: a falsy string encoding looked up', NB, 'jsvalue.Truthy(encoding) && name != "utf8"', 'name != "utf8"'],
  ['write: UCS-2 big-endian', NB, 'b = append(b, byte(u), byte(u>>8))', 'b = append(b, byte(u>>8), byte(u))'],
  ['write: latin1 drops the top bit', NB, 'b[i] = byte(u) // V8', 'b[i] = byte(u) & 0x7F // V8'],
  ['FromArrayBuffer: a NaN offset kept', NB, '\t\tif math.IsNaN(offset) {\n\t\t\toffset = 0\n\t\t}\n', ''],
  ['FromArrayBuffer: maxLength 0 is out of bounds', NB, 'if maxLength < 0 {', 'if maxLength <= 0 {'],
  ['FromArrayBuffer: a length equal to maxLength is out of bounds', NB, 'if n > maxLength {', 'if n >= maxLength {'],
  ['FromArrayBuffer: a negative length kept', NB, '\t} else {\n\t\tn = 0\n\t}', '\t}'],
  ['FromArrayBuffer: the offset error names length', NB, 'panic(errBufferOutOfBounds("offset"))', 'panic(errBufferOutOfBounds("length"))'],
  ['Uint8View: no upper bound of the offset', NB, 'if offset < 0 || offset > maxIndex {', 'if offset < 0 {'],
  ['Uint8View: an offset past the end left to jsvalue', NB, '\t\tif bufferLength-offset < 0 {\n\t\t\tpanic(startOffsetError(byteOffset))\n\t\t}\n', ''],
  ['Uint8View: a length past the end left to jsvalue', NB, 'n < 0 || n > maxIndex || offset+n > bufferLength', 'n < 0 || n > maxIndex'],
  ['toIntegerOrInfinity: floor', NB, 'return math.Trunc(f) + 0', 'return math.Floor(f) + 0'],
  ['ToStringBase64: the URL alphabet', NC, 'base64.StdEncoding.EncodeToString(b)', 'base64.URLEncoding.EncodeToString(b)'],
  // internal/nodebuf: the codecs
  ['utf8Bytes: a lone surrogate as ?', NC, 'b = append(b, 0xEF, 0xBF, 0xBD)', 'b = append(b, \'?\')'],
  ['utf8Bytes: no pairs', NC, 'case u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF:', 'case false:'],
  ['DecodeUTF8: E0 overlongs accepted', NC, '\t\t\t\t\tlower = 0xA0\n', ''],
  ['DecodeUTF8: surrogates accepted', NC, '\t\t\t\t\tupper = 0x9F\n', ''],
  ['DecodeUTF8: F0 overlongs accepted', NC, '\t\t\t\t\tlower = 0x90\n', ''],
  ['DecodeUTF8: past U+10FFFF accepted', NC, '\t\t\t\t\tupper = 0x8F\n', ''],
  ['DecodeUTF8: C0 and C1 start sequences', NC, 'case c >= 0xC2 && c <= 0xDF:', 'case c >= 0xC0 && c <= 0xDF:'],
  ['DecodeUTF8: an endless loop (the breaking byte and the one before read again)', NC, '\t\t\ti-- // the byte is read again\n', '\t\t\ti -= 2 // the byte is read again\n'],
  ['DecodeUTF8: the breaking byte not read again', NC, '\t\t\ti-- // the byte is read again\n', ''],
  ['DecodeUTF8: a cut sequence at the end dropped', NC, '\tif needed != 0 {\n\t\tout = utf8.AppendRune(out, utf8.RuneError)\n\t}\n', ''],
  ['DecodeUTF8: the bounds not reset', NC, '\t\tlower, upper = 0x80, 0xBF\n\t\tcodePoint = codePoint<<6', '\t\tcodePoint = codePoint<<6'],
  ['unbase64: no -', NC, "case c == '+' || c == '-':", "case c == '+':"],
  ['unbase64: no _', NC, "case c == '/' || c == '_':", "case c == '/':"],
  ['base64Decode: invalid groups decoded fast', NC, 'if (a|b|c|d)&0x80 != 0 {', 'if false {'],
  ['base64Decode: the groups not realigned', NC, '\t\t\tmaxI = i + (srclen-i)/4*4\n', ''],
  ['base64Decode: no tail', NC, '\tif i < srclen && len(dst) < dstlen {\n\t\tbase64DecodeGroupSlow', '\tif false {\n\t\tbase64DecodeGroupSlow'],
  ['base64DecodeGroupSlow: = does not stop', NC, "if c == '=' || *i >= srclen {", 'if *i >= srclen {'],
  ['base64DecodeGroupSlow: units clamped, not cut', NC, 'c := byte(units[*i])', 'c := byte(min(units[*i], 0xFF))'],
  ['hexDecode: a bad second digit decoded', NC, 'if a < 0 || b < 0 {', 'if a < 0 {'],
  ['hexDecode: an odd digit read', NC, 'i*2+1 < len(units)', 'i*2 < len(units)'],
  ['TextDecoderDecode: the byte order mark kept', NC, '\tif len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {\n\t\tb = b[3:]\n\t}\n', ''],
  ['TextEncoderEncode: undefined is "undefined"', NC, '\tif !jsvalue.IsUndefined(input) {\n\t\ts = jsvalue.ToString(input)\n\t}', '\ts = jsvalue.ToString(input)'],
  ['TextDecoderDecode: anything decoded', NC, 'if b == nil && !isBytes(input) {', 'if false {'],
  ['surrogateAt: high surrogates only', NU, 's[i+1] >= 0xA0 && s[i+1] <= 0xBF', 's[i+1] >= 0xA0 && s[i+1] <= 0xAF'],
  ['Units: invalid bytes dropped', NU, '\t\tout = append(out, uint16(r))\n\t}\n\treturn out', '\t\tif r != utf8.RuneError {\n\t\t\tout = append(out, uint16(r))\n\t\t}\n\t}\n\treturn out'],
  ['FromUnits: pairs kept apart', NU, 'if u >= 0xD800 && u <= 0xDBFF && i+1 < len(units)', 'if false && i+1 < len(units)'],

  // internal/jsx
  ['Get: a string\'s length in bytes', JX, '\t\t\treturn float64(len(units))\n', '\t\t\treturn float64(len(x))\n'],
  ['Get: a typed array at offset 0', JX, '\t\t\t\treturn float64(x.ByteOffset())\n', '\t\t\t\treturn 0.0\n'],
  ['Get: a []byte\'s buffer a copy', JX, 'return jsvalue.NewArrayBuffer(x)', 'return jsvalue.NewArrayBuffer(append([]byte(nil), x...))'],
  ['Get: a DataView\'s length of its buffer', JX, '\t\t\treturn float64(x.ByteLength())\n\t\t}\n\t\treturn Undefined\n\tcase *jsvalue.ArrayBuffer:', '\t\t\treturn float64(x.Buffer().ByteLength())\n\t\t}\n\t\treturn Undefined\n\tcase *jsvalue.ArrayBuffer:'],
  ['Set: sloppy on strings', JX, '\tcase string, bool, jsvalue.Symbol, *big.Int:', '\tcase bool, jsvalue.Symbol, *big.Int:'],
  ['Set: sloppy on numbers', JX, '\tif jsvalue.IsNumber(v) {\n\t\tpanic(createError(key, v))\n\t}\n', ''],
  ['createError: the value as typed', JX, ' + jsvalue.TypeOf(v) + " \'"', ' + " \'"'],
  ['Sub: BigInts added', JX, 'return new(big.Int).Sub(bx, by)', 'return new(big.Int).Add(bx, by)'],
  ['ShiftLeft: the count not taken modulo 32', JX, '(jsnum.ToUint32(y.(float64)) & 31)', 'jsnum.ToUint32(y.(float64))'],
  ['NewArrayBuffer: negative lengths taken', JX, '\tif n < 0 || n > maxIndex {\n\t\tpanic(&jsvalue.RangeError{Message: "Invalid array buffer length"})', '\tif n > maxIndex {\n\t\tpanic(&jsvalue.RangeError{Message: "Invalid array buffer length"})'],
  ['NewUint8Array: a Map\'s values only', JX, 'entries[i] = []any{keys[i], values[i]}', 'entries[i] = values[i]'],
  ['NewUint8Array: an array-like read from 1', JX, 'b[i] = toUint8(ToNumber(Get(v, strconv.Itoa(i))))', 'b[i] = toUint8(ToNumber(Get(v, strconv.Itoa(i+1))))'],
  ['NewUint8Array: a negative primitive is empty', JX, '\t\tif n < 0 || n > maxIndex {\n\t\t\tpanic(&jsvalue.RangeError{Message: "Invalid typed array length: "', '\t\tif n > maxIndex {\n\t\t\tpanic(&jsvalue.RangeError{Message: "Invalid typed array length: "'],
  ['toUint8: clamped', JX, 'return byte(int64(math.Mod(math.Trunc(f), 256)+256) % 256)', 'return byte(math.Max(0, math.Min(255, math.Trunc(f))))'],
  ['SetUint8: the byte past the end written', JX, '\tif i+1 > float64(view.ByteLength()) {\n\t\tpanic(outside)\n\t}\n', ''],
  ['ForEach: elements gone still visited', JX, '\t\t\t\tif k < x.Len() {\n\t\t\t\t\tfn(x.At(k), float64(k), x)\n\t\t\t\t}', '\t\t\t\tfn(x.At(k), float64(k), x)'],
  ['ForEach: a Map\'s keys as values', JX, 'fn(values[i], keys[i], x)', 'fn(keys[i], values[i], x)'],
  ['OwnEnumerable: a string\'s bytes', JX, 'values = append(values, nodebuf.FromUnits(units[i:i+1]))', 'values = append(values, x[i:i+1])'],
  ['Spread: __proto__ assigned', JX, '\t\to.Set(k, values[i])\n', '\t\to.Put(k, values[i])\n'],
  ['SetKey: a symbol key by its string', JX, '\tif s, ok := key.(jsvalue.Symbol); ok {\n\t\tif o, isObject', '\tif s, ok := key.(jsvalue.Symbol); ok && false {\n\t\tif o, isObject'],

  // internal/nodeurl
  ['parse: spaces kept at the ends', UR, 'for start < end && input[start] <= 0x20 {', 'for start < end && input[start] < 0x20 {'],
  ['parse: tabs kept', UR, "if c != '\\t' && c != '\\n' && c != '\\r' {", "if c != '\\n' && c != '\\r' {"],
  ['parse: the scheme\'s case kept', UR, 'buffer = append(buffer, toLower(c))', 'buffer = append(buffer, c)'],
  ['parse: no dot in schemes', UR, "if isAlpha(c) || isDigit(c) || c == '+' || c == '-' || c == '.' {", "if isAlpha(c) || isDigit(c) || c == '+' || c == '-' {"],
  ['specialPorts: https at 444', UR, '"https": 443', '"https": 444'],
  ['authority: a second @ not escaped', UR, '\t\t\t\t\tbuffer = append([]rune("%40"), buffer...)\n', ''],
  ['authority: every : separates', UR, "if cp == ':' && !passwordTokenSeen {", "if cp == ':' {"],
  ['authority: an empty host after @ accepted', UR, '\t\t\t\tif atSignSeen && len(buffer) == 0 {\n\t\t\t\t\treturn fail()\n\t\t\t\t}\n', ''],
  ['host: a colon in brackets is a port', UR, "case c == ':' && !insideBrackets:", "case c == ':' && (insideBrackets || !insideBrackets):"],
  ['port: 65536 taken', UR, 'if port > 65535 {', 'if port > 65536 {'],
  ['port: the default kept', UR, 'if def, ok := specialPorts[u.scheme]; ok && def == port {', 'if false {'],
  ['file host: localhost kept', UR, '\t\t\t\t\tif h.kind == hostDomain && h.domain == "localhost" {\n\t\t\t\t\t\th = host{kind: hostEmpty}\n\t\t\t\t\t}\n', ''],
  ['isWindowsDriveLetter: no |', UR, "(b[1] == ':' || b[1] == '|')", "b[1] == ':'"],
  ['path: a drive letter not normalized', UR, 'seg = string(buffer[0]) + ":"', 'seg = string(buffer)'],
  ['isDoubleDot: no %2e%2e', UR, 'case "..", ".%2e", "%2e.", "%2e%2e":', 'case "..", ".%2e", "%2e.":'],
  ['isSingleDot: case-sensitive', UR, 'strings.EqualFold(s, "%2e")', 's == "%2e"'],
  ['shorten: a drive letter popped', UR, '\tif u.scheme == "file" && len(u.path) == 1 && startsWithNormalizedWindowsDriveLetter(u.path[0]) {\n\t\treturn\n\t}\n', ''],
  ['shorten: only a segment that is a drive letter kept (the URL Standard, not Ada)', UR, 'return len(s) >= 2 && isAlpha(rune(s[0])) && s[1] == \':\'', 'return len(s) == 2 && isAlpha(rune(s[0])) && s[1] == \':\''],
  ['opaque path: a space before ? kept', UR, 'u.path[0] += "%20"', 'u.path[0] += " "'],
  ['specialQuerySet: no apostrophe', UR, "return querySet(c) || c == '\\''", 'return querySet(c)'],
  ['pathSet: no ^', UR, "c == '?' || c == '^' || c == '`'", "c == '?' || c == '`'"],
  ['fragmentSet: no backtick', UR, "c == '>' || c == '`'\n}", "c == '>'\n}"],
  ['userinfoSet: no :', UR, "c == '/' || c == ':' || c == ';'", "c == '/' || c == ';'"],
  ['percentEncode: lower-case hex', UR, 'b.WriteString("%" + strings.ToUpper(strconv.FormatUint(uint64(x)>>4, 16)) + strings.ToUpper(strconv.FormatUint(uint64(x)&15, 16)))', 'b.WriteString("%" + strconv.FormatUint(uint64(x)>>4, 16) + strconv.FormatUint(uint64(x)&15, 16))'],
  ['percentDecode: an escape at the end kept', UR, "if s[i] == '%' && i+2 < len(s)", "if s[i] == '%' && i+3 < len(s)"],
  ['isForbiddenHost: no ^', UR, "case 0, '\\t', '\\n', '\\r', ' ', '#', '/', ':', '<', '>', '?', '@', '[', '\\\\', ']', '^', '|':", "case 0, '\\t', '\\n', '\\r', ' ', '#', '/', ':', '<', '>', '?', '@', '[', '\\\\', ']', '|':"],
  ['isForbiddenDomain: no %', UR, "c <= 0x1F || c == '%' || c == 0x7F", 'c <= 0x1F || c == 0x7F'],
  ['parseHost: opaque hosts unchecked', UR, '\t\tfor _, c := range input {\n\t\t\tif isForbiddenHost(c) {\n\t\t\t\treturn host{}, invalid(scalar)\n\t\t\t}\n\t\t}\n', ''],
  ['parseHost: domains not lower-cased', UR, 'ascii := strings.ToLower(domain)', 'ascii := domain'],
  ['endsInANumber: digits only by the IPv4 number parser', UR, "\tif last != \"\" && strings.Trim(last, \"0123456789\") == \"\" {\n\t\treturn true\n\t}\n", ''],
  ['parseIPv4Number: a leading 0 is decimal', UR, 'radix, s = 8, s[1:]', 'radix, s = 10, s[1:]'],
  ['parseIPv4Number: 0x alone fails', UR, '\tif s == "" {\n\t\treturn 0, true\n\t}\n\tvar v uint64', '\tif s == "" {\n\t\treturn 0, false\n\t}\n\tvar v uint64'],
  ['parseIPv4Number: digits past the radix', UR, '\t\tif d >= radix {\n\t\t\treturn 0, false\n\t\t}\n', ''],
  ['parseIPv4: five parts', UR, 'if len(parts) > 4 {', 'if len(parts) > 5 {'],
  ['parseIPv4: a first part past 255', UR, '\t\tif n > 255 {\n\t\t\treturn 0, false\n\t\t}\n', '\t\t_ = n\n'],
  ['parseIPv4: the limit itself taken', UR, 'if last >= limit {', 'if last > limit {'],
  ['parseIPv4: parts shifted one byte less', UR, 'ipv4 += n << (8 * (3 - i))', 'ipv4 += n << (8 * (2 - i))'],
  ['parseIPv6: three IPv4 numbers', UR, 'if numbersSeen != 4 {', 'if numbersSeen < 3 {'],
  ['parseIPv6: leading zeros in IPv4', UR, '\t\t\t\t\tcase 0:\n\t\t\t\t\t\treturn address, false\n', ''],
  ['parseIPv6: IPv4 numbers past 255', UR, '\t\t\t\t\tif ipv4Piece > 255 {\n\t\t\t\t\t\treturn address, false\n\t\t\t\t\t}\n', ''],
  ['parseIPv6: the swap one place off', UR, 'address[pieceIndex], address[compress+swaps-1] = address[compress+swaps-1], address[pieceIndex]', 'address[pieceIndex], address[compress+swaps-1] = address[compress+swaps-1], address[pieceIndex]\n\t\t\tif swaps == 1 {\n\t\t\t\taddress[pieceIndex] = 0\n\t\t\t}'],
  ['serializeIPv6: the last of equal runs', UR, 'if j-i > best {', 'if j-i >= best {'],
  ['Hostname: no brackets', UR, 'return "[" + serializeIPv6(h.ipv6) + "]"', 'return serializeIPv6(h.ipv6)'],
  ['Search: "?" for an empty query', UR, 'if !u.hasQuery || u.query == "" {', 'if !u.hasQuery {'],
  ['Href: no /.', UR, '\t\tout += "/."\n', ''],
  ['usv: lone surrogates kept', UR, '\t\t\tout[i] = 0xFFFD\n', ''],

  // is-array-buffer
  ['IsArrayBuffer: a nil buffer is one', IAB, 'return ok && b != nil', 'return ok && (b != nil || true)'],
  // util-buffer-from
  ['FromArrayBuffer: no default offset', BF, '\tif jsvalue.IsUndefined(offset) {\n\t\toffset = 0.0\n\t}\n', ''],
  ['FromArrayBuffer: the length after the check', BF, '\tif jsvalue.IsUndefined(length) {\n\t\tlength = jsx.Sub(jsx.Get(input, "byteLength"), offset)\n\t}\n\tif !isarraybuffer.IsArrayBuffer(input) {\n\t\tpanic(&jsvalue.TypeError{Message: `The "input" argument must be ArrayBuffer. Received type ` +\n\t\t\tjsvalue.TypeOf(input) + " (" + jsvalue.ToString(input) + ")"})\n\t}', '\tif !isarraybuffer.IsArrayBuffer(input) {\n\t\tpanic(&jsvalue.TypeError{Message: `The "input" argument must be ArrayBuffer. Received type ` +\n\t\t\tjsvalue.TypeOf(input) + " (" + jsvalue.ToString(input) + ")"})\n\t}\n\tif jsvalue.IsUndefined(length) {\n\t\tlength = jsx.Sub(jsx.Get(input, "byteLength"), offset)\n\t}'],
  ['FromArrayBuffer: String of the input', BF, 'jsvalue.TypeOf(input) + " (" + jsvalue.ToString(input) + ")"})\n\t}\n\treturn nodebuf.FromArrayBuffer', 'jsvalue.TypeOf(input) + " (" + jsvalue.String(input) + ")"})\n\t}\n\treturn nodebuf.FromArrayBuffer'],
  ['FromString: another message', BF, 'must be of type string. Received type ', 'must be a string. Received type '],
  // util-utf8
  ['ToUint8Array: a string as a length', U8, '\tif _, ok := data.(string); ok {\n\t\treturn FromUtf8(data)\n\t}\n', ''],
  ['viewOf: from the buffer\'s start', U8, 'return jsx.Uint8ArrayOf(buffer, byteOffset, byteLength/1)', '_ = byteOffset\n\treturn jsx.Uint8ArrayOf(buffer, 0.0, byteLength/1)'],
  ['ToUtf8: byteLength unchecked', U8, ' ||\n\t\tjsvalue.TypeOf(jsx.Get(input, "byteLength")) != "number" {', ' {'],
  ['ToUtf8: the buffer read last', U8, '\tbuffer := jsx.Get(input, "buffer")\n\tbyteOffset := jsx.Get(input, "byteOffset")\n\tbyteLength := jsx.Get(input, "byteLength")', '\tbyteOffset := jsx.Get(input, "byteOffset")\n\tbyteLength := jsx.Get(input, "byteLength")\n\tbuffer := jsx.Get(input, "buffer")'],
  ['browser ToUtf8: no check', U8B, '\tif jsvalue.TypeOf(input) != "object" || jsvalue.TypeOf(jsx.Get(input, "byteOffset")) != "number" ||', '\tif false && jsvalue.TypeOf(jsx.Get(input, "byteOffset")) != "number" ||'],
  ['browser ToUint8Array: views copied', U8B, '\tif jsx.IsView(data) {', '\tif false {'],
  // util-base64
  ['FromBase64: the length itself checked', B64, 'return math.Mod(n*3, 4) == 0', 'return math.Mod(n, 4) == 0'],
  ['isBase64: three =', B64, 'n < 2', 'n < 3'],
  ['isAlphabet: no /', B64, " || c == '+' || c == '/'", " || c == '+'"],
  ['ToBase64: strings not encoded first', B64, '\tif _, ok := input.(string); ok {\n\t\tinput = utilutf8.FromUtf8(input)', '\tif _, ok := input.(string); ok && false {\n\t\tinput = utilutf8.FromUtf8(input)'],
  ['numeric: a BigInt length multiplied', B64, '\tif b, ok := length.(*big.Int); ok && b != nil {\n\t\tpanic(', '\tif b, ok := length.(*big.Int); ok && b == nil {\n\t\tpanic('],
  ['browser propertyKey: a symbol made a string, the element read twice', B64B, '\tif _, ok := v.(jsvalue.Symbol); ok {\n\t\treturn "\\x00symbol"', '\tif _, ok := v.(jsvalue.Symbol); ok && false {\n\t\treturn "\\x00symbol"'],
  ['browser FromBase64: == drops one', B64B, '\t\ttotalByteLength -= 2\n', '\t\ttotalByteLength--\n'],
  ['browser FromBase64: = does not shift', B64B, '\t\t\t\tbits >>= bitsPerLetter\n', ''],
  ['browser FromBase64: the byte after', B64B, 'jsx.SetUint8(dataView, chunkOffset+k,', 'jsx.SetUint8(dataView, chunkOffset+k+1,'],
  ['browser slice: an array\'s slice not found', B64B, '\tif jsvalue.IsArray(input) {\n\t\treturn input\n\t}\n\treturn jsx.CallMethod(input, "slice"', '\treturn jsx.CallMethod(input, "slice"'],
  ['browser slice: a string\'s first units', B64B, 'start := max(len(units)+n, 0)\n\t\treturn nodebuf.FromUnits(units[start:])', 'return nodebuf.FromUnits(units[:min(-n, len(units))])'],
  ['browser ToBase64: arrays refused', B64B, 'if !isArrayLike && !isUint8Array {', 'if !isUint8Array && (isArrayLike || !isArrayLike) {'],
  ['browser ToBase64: no padding', B64B, '\t\tstr += "=="[:4-int(bitClusterCount)]\n', ''],
  ['browser ToBase64: the next byte over', B64B, '(limit-j-1)*bitsPerByte)', '(limit-j)*bitsPerByte)'],
  // types
  ['FieldPosition: names swapped', TY, '\t\treturn "HEADER"\n', '\t\treturn "TRAILER"\n'],
  ['GetDefaultClientConfiguration: null sha256 left out', TC, 'if !jsvalue.IsUndefined(jsx.Get(runtimeConfig, "sha256")) {', 'if !jsvalue.IsNullish(jsx.Get(runtimeConfig, "sha256")) {'],
  ['GetDefaultClientConfiguration: null md5 kept', TC, 'if !jsvalue.IsNullish(jsx.Get(runtimeConfig, "md5")) {', 'if !jsvalue.IsUndefined(jsx.Get(runtimeConfig, "md5")) {'],
  ['GetDefaultClientConfiguration: sha256 read early', TC, '\t\t\t"checksumConstructor", func() any { return jsx.Get(runtimeConfig, "sha256") },', '\t\t\t"checksumConstructor", func(v any) func() any { return func() any { return v } }(jsx.Get(runtimeConfig, "sha256")),'],
  ['ResolveDefaultRuntimeConfig: the constructor first', TC, '\t\tkey := jsx.CallMethod(checksumAlgorithm, "algorithmId", "checksumAlgorithm.algorithmId")\n\t\tvalue := jsx.CallMethod(checksumAlgorithm, "checksumConstructor", "checksumAlgorithm.checksumConstructor")', '\t\tvalue := jsx.CallMethod(checksumAlgorithm, "checksumConstructor", "checksumAlgorithm.checksumConstructor")\n\t\tkey := jsx.CallMethod(checksumAlgorithm, "algorithmId", "checksumAlgorithm.algorithmId")'],
  ['DefaultClientConfiguration: a new list function at each read', TC, '\tcase "checksumAlgorithms":\n\t\treturn c.list', '\tcase "checksumAlgorithms":\n\t\treturn func() any { return c.checksumAlgorithms }'],
  // util-middleware
  ['GetSmithyContext: a falsy context kept', MW, 'jsvalue.Truthy(v) {', '!jsvalue.IsNullish(v) {'],
  ['GetSmithyContext: sloppy assignment', MW, 'jsx.Set(context, types.SMITHY_CONTEXT_KEY, o)', 'js.Set(context, types.SMITHY_CONTEXT_KEY, o)', '"github.com/gav4you/npmgo/internal/jsloop"', '"github.com/gav4you/npmgo/internal/js"\n\t"github.com/gav4you/npmgo/internal/jsloop"'],
  ['NormalizeProvider: functions wrapped', MW, 'if jsvalue.TypeOf(input) == "function" {', 'if false {'],
  ['NormalizeProvider: a promise at each call', MW, 'return func() *jspromise.Promise { return promisified }', '_ = promisified\n\treturn func() *jspromise.Promise { return jspromise.Resolve(q, input) }'],
  // property-provider: errors
  ['newError: a boolean ignored', PE, '\t\ttryNextLink = b\n', '\t\t_ = b\n'],
  ['newError: a null tryNextLink kept', PE, '\t\tif jsvalue.IsNullish(tryNextLink) {', '\t\tif jsvalue.IsUndefined(tryNextLink) {'],
  ['newError: the arrows swapped', PE, '\t\t\t\tarrow = "->"\n', '\t\t\t\tarrow = "(!)"\n'],
  ['newError: debug without this', PE, 'jsop.Call(debug, logger, "logger?.debug", text)', 'jsop.Call(debug, jsvalue.Undefined{}, "logger?.debug", text)'],
  ['newError: a debug that is null called', PE, 'if debug := jsx.Get(logger, "debug"); !jsvalue.IsNullish(debug) {', 'if debug := jsx.Get(logger, "debug"); true {'],
  ['newError: the subclass\'s name not set', PE, '\t\te.props.Set("name", class)\n', ''],
  ['newError: undefined made a message', PE, '\tif !jsvalue.IsUndefined(message) { // super(message)', '\tif true { // super(message)'],
  ['newError: options read in the other order', PE, '\t\tlogger = jsx.Get(options, "logger")\n\t\ttryNextLink = jsx.Get(options, "tryNextLink")', '\t\ttryNextLink = jsx.Get(options, "tryNextLink")\n\t\tlogger = jsx.Get(options, "logger")'],
  ['put: stack enumerable', PE, '\tcase key == "stack":\n\t\te.stack, e.hasStack = value, true\n', ''],
  ['assign: a string not copied', PE, '\t\tfor i := range units {\n\t\t\te.put(jsvalue.ToString(i), nodebuf.FromUnits(units[i:i+1]))\n\t\t}\n', '\t\t_ = units\n'],
  ['assign: symbols not copied', PE, '\t\tfor _, sym := range s.props.SymbolKeys() {\n\t\t\te.props.SetSymbol(sym, s.props.GetSymbol(sym))\n\t\t}\n', ''],
  ['Get: a missing message is undefined', PE, '\t\treturn ""\n\tcase "stack":', '\t\treturn jsvalue.Undefined{}\n\tcase "stack":'],
  ['Has: message not in', PE, 'e.props.Has(name) || name == "message" ||', 'e.props.Has(name) ||'],
  // property-provider: providers
  ['await: a turn more', PP, '\tjspromise.Resolve(q, v).Then(\n', '\tjspromise.Resolve(q, v).Then(func(x any) any { return x }, nil).Then(\n'],
  ['Chain: no next link', PP, 'if !jsvalue.IsNullish(err) && jsvalue.Truthy(jsx.Get(err, "tryNextLink")) {', 'if false {'],
  ['Chain: the last error lost', PP, '\t\t\t\t\tthrow(lastProviderError)\n', '\t\t\t\t\t_ = lastProviderError\n\t\t\t\t\tthrow(jsvalue.Undefined{})\n'],
  ['Chain: another message', PP, 'NewProviderError("No providers in chain")', 'NewProviderError("No providers")'],
  ['Chain: a synchronous throw not caught', PP, '\t\t\t\tif err, threw := try(func() { v = js.Call(provider, "provider") }); threw {\n\t\t\t\t\tcatch(i, err)\n\t\t\t\t\treturn\n\t\t\t\t}', '\t\t\t\tv = js.Call(provider, "provider")'],
  ['Memoize: a falsy pending call shared', PP, 'if !jsvalue.Truthy(pending) {', 'if jsvalue.IsUndefined(pending) {'],
  ['Memoize: pending kept', PP, '\t\t\t\tpending = jsvalue.Undefined{} // finally\n', ''],
  ['Memoize: no result kept', PP, '\t\t\t\thasResult = true\n', ''],
  ['Memoize: never constant', PP, '\t\t\t\t\tisConstant = true\n', ''],
  ['Memoize: forceRefresh ignored', PP, 'return !jsvalue.IsNullish(options) && jsvalue.Truthy(jsx.Get(options, "forceRefresh"))', 'return false'],
  ['Memoize: a null isExpired is none', PP, 'if jsvalue.IsUndefined(isExpired) {', 'if jsvalue.IsNullish(isExpired) {'],
  ['Memoize: constant not reset', PP, '\t\t\t\tisConstant = false\n', ''],
  // protocol-http
  ['NewField: no default kind', HF, '\t\tf.Kind = float64(types.FieldPosition_HEADER)\n', '\t\tf.Kind = jsvalue.Undefined{}\n\t\t_ = types.FieldPosition_HEADER\n'],
  ['Field.Add: a Go slice left as it is', HF, '\t\tf.Values = jsvalue.NewArray(append(append([]any(nil), jsvalue.Items(f.Values)...), value)...)\n', '\t\t_ = value\n'],
  ['Field.Remove: loose equality', HF, 'notValue := func(v any) bool { return !js.Same(v, value) }', 'notValue := func(v any) bool { return !js.Loose(v, value) }'],
  ['Field.String: spaces not quoted', HF, ' || jsvalue.Truthy(includes(v, " "))', ''],
  ['includes: strings searched by bytes', HF, 'return jsop.IndexOf(str, "v.indexOf", s) != -1.0', 'return len(str) > 1 && jsop.IndexOf(str, "v.indexOf", s) != -1.0'],
  ['SetField: names not lower-cased', HF, '\t\treturn jsvalue.ToLowerCase(s)\n', '\t\treturn s\n'],
  ['SetField: __proto__ an own key', HF, '\tif k == "__proto__" && !f.entries.Has(k) {\n\t\tif js.IsObject(field) {\n\t\t\tf.proto = field\n\t\t}\n\t\treturn\n\t}\n', ''],
  ['GetField: the prototype not read', HF, '\tif f.proto != nil {\n\t\treturn js.Get(f.proto, k)\n\t}\n', ''],
  ['GetByType: loose equality', HF, 'if js.Same(jsx.Get(field, "kind"), kind) {', 'if js.Loose(jsx.Get(field, "kind"), kind) {'],
  ['NewFields: no default encoding', HF, '\t\tencoding = "utf-8"\n', ''],
  ['NewHttpRequest: no default method', HH, 'r.Method = or(jsx.Get(options, "method"), "GET")', 'r.Method = jsx.Get(options, "method")'],
  ['NewHttpRequest: a protocol\'s colon doubled', HH, 'if !jsvalue.StrictEquals(sliceLast(jsx.Get(options, "protocol")), ":") {', 'if true {'],
  ['NewHttpRequest: a path\'s slash doubled', HH, 'if !jsvalue.StrictEquals(charAt0(jsx.Get(options, "path")), "/") {', 'if true {'],
  ['NewHttpRequest: the body read last', HH, '\tr.Body = jsx.Get(options, "body")\n\tif jsvalue.Truthy(jsx.Get(options, "protocol")) {', '\tif jsvalue.Truthy(jsx.Get(options, "protocol")) {', '\tr.Username = jsx.Get(options, "username")', '\tr.Body = jsx.Get(options, "body")\n\tr.Username = jsx.Get(options, "username")'],
  ['NewHttpRequest: a falsy query kept', HH, 'r.Query = or(jsx.Get(options, "query"), func() any { return jsvalue.NewObject() })', 'r.Query = jsx.Get(options, "query")'],
  ['sliceLast: an array\'s slice not found', HH, '\tif jsvalue.IsArray(v) {\n\t\treturn v\n\t}\n\treturn jsx.CallMethod(v, "slice"', '\treturn jsx.CallMethod(v, "slice"'],
  ['CloneHttpRequest: headers shared', HH, 'options.Set("headers", jsx.Spread(jsx.Get(request, "headers")))', 'options.Set("headers", jsx.Get(request, "headers"))'],
  ['cloneQuery: arrays shared', HH, 'next.Set(paramName, jsvalue.NewArray(jsvalue.Items(param)...))', 'next.Set(paramName, param)'],
  ['IsHttpRequest: path not checked', HH, ' &&\n\t\tjsx.Has(request, "path") &&', ' &&'],
  ['IsHttpResponse: headers not checked', HH, ' &&\n\t\tjsvalue.TypeOf(jsx.Get(response, "headers")) == "object"', ''],
  ['UpdateHttpClientConfig: a null handler called', HH, '\tif jsvalue.IsNullish(handler) {\n\t\treturn\n\t}\n', ''],
  ['ResolveHttpHandlerRuntimeConfig: another message', HH, '"httpHandlerExtensionConfiguration.httpHandler"', '"config.httpHandler"'],
  ['IsValidHostname: no hyphens', HH, "if !alnum(s[i]) && s[i] != '.' && s[i] != '-' {", "if !alnum(s[i]) && s[i] != '.' {"],
  ['IsValidHostname: one character', HH, 'if len(s) < 2 ||', 'if len(s) < 1 ||'],
  // querystring-parser
  ['ParseQueryString: every leading ? removed', QS, 'return strings.TrimPrefix(s, "?")', 'return strings.TrimLeft(s, "?")'],
  ['ParseQueryString: a missing value undefined', QS, 'var key, value any = jsvalue.Undefined{}, nil', 'var key, value any = jsvalue.Undefined{}, jsvalue.Undefined{}'],
  ['ParseQueryString: null values decoded', QS, '\t\tif jsvalue.Truthy(value) {\n\t\t\tvalue = decodeURIComponent(value)', '\t\tif !jsvalue.IsUndefined(value) {\n\t\t\tvalue = decodeURIComponent(value)'],
  ['ParseQueryString: an array replaced', QS, '\t\tcase isArray(query.Get(k)):\n\t\t\tquery.Get(k).(*jsvalue.Array).Push(value)\n', ''],
  ['Has: nothing inherited from the array', QS, '\t\tif key == "length" || arrayPrototypeNames[key] != nil {\n\t\t\treturn true\n\t\t}\n', ''],
  ['Has: nothing inherited', QS, '\treturn js.ObjectPrototypeNames[key]\n}\n\n// Get is query[key]', '\treturn false\n}\n\n// Get is query[key]'],
  ['set: __proto__ an own key', QS, '\tif key == "__proto__" && !q.own.Has(key) {\n\t\tif a, ok := value.(*jsvalue.Array); ok {\n\t\t\tq.proto = a\n\t\t}\n\t\treturn\n\t}\n', ''],
  ['Get: __proto__ read as Object.prototype always', QS, '\tif key == "__proto__" {\n\t\treturn q.Proto()\n\t}\n', '\tif key == "__proto__" {\n\t\treturn ObjectPrototype\n\t}\n'],
  ['split: the call error for a destructuring', QS, '\t\tif destructure {\n', '\t\tif false {\n'],
  ['notIterable: null as object', QS, '\tcase nil:\n\t\treturn "object null"\n', '\tcase nil:\n\t\treturn "object"\n'],
  ['iterate: a string by units', QS, '\t\t\tif units[i] >= 0xD800 && units[i] <= 0xDBFF && i+1 < len(units)', '\t\t\tif false && i+1 < len(units)'],
  // url-parser
  ['ParseUrl: the port by Number', UP, 'portValue = jsnum.ParseInt(jsvalue.ToString(port))', 'portValue = jsvalue.ToNumber(port)\n\t\t_ = jsnum.ParseInt'],
  ['ParseUrl: an empty search parsed', UP, 'if jsvalue.Truthy(search) {', 'if !jsvalue.IsUndefined(search) {'],
  ['ParseUrl: pathname read first', UP, '\thostname := jsx.Get(url, "hostname")\n\tpathname := jsx.Get(url, "pathname")', '\tpathname := jsx.Get(url, "pathname")\n\thostname := jsx.Get(url, "hostname")'],
  ['ParseUrl: another message', UP, "of 'url' as it is null.", "of 'url' as it is undefined."],

  // Added by the review (2026-12-08): the branches its fixes added, the places where an entry above changes only the
  // first of several occurrences of its text, and what a mechanical scan of single-token changes found no test for.
  ['getEncodingOps: UCS2 in upper case is utf8', NB, '\t\tif name == "ucs2" {\n\t\t\treturn encUCS2, true\n\t\t}\n\tcase 5:', '\t\tif name == "ucs2" {\n\t\t\treturn encUTF8, true\n\t\t}\n\tcase 5:'],
  ['getEncodingOps: ucs-2 is utf8', NB, '\t\tif name == "ucs-2" {\n\t\t\treturn encUCS2, true\n\t\t}\n\t\tname = lower()', '\t\tif name == "ucs-2" {\n\t\t\treturn encUTF8, true\n\t\t}\n\t\tname = lower()'],
  ['getEncodingOps: UCS-2 in upper case is utf8', NB, '\t\tif name == "ucs-2" {\n\t\t\treturn encUCS2, true\n\t\t}\n\tcase 7:', '\t\tif name == "ucs-2" {\n\t\t\treturn encUTF8, true\n\t\t}\n\tcase 7:'],
  ['getEncodingOps: names of four units not lower-cased', NB, '\t\tname = lower()\n\t\tif name == "utf8" {', '\t\tif name == "utf8" {'],
  ['getEncodingOps: names of five units not lower-cased', NB, '\t\tname = lower()\n\t\tif name == "utf-8" {', '\t\tif name == "utf-8" {'],
  ['getEncodingOps: names of six units not lower-cased', NB, '\t\tname = lower()\n\t\tif name == "latin1" || name == "binary" {', '\t\tif name == "latin1" || name == "binary" {'],
  ['getEncodingOps: UTF16LE in upper case is unknown', NB, 'if name == "utf16le" || lower() == "utf16le" {', 'if name == "utf16le" {'],
  ['getEncodingOps: UTF-16LE in upper case is unknown', NB, 'if name == "utf-16le" || lower() == "utf-16le" {', 'if name == "utf-16le" {'],
  ['getEncodingOps: any name of nine units is base64url', NB, 'if name == "base64url" || lower() == "base64url" {', 'if true {'],
  ['getEncodingOps: any name of three units is hex', NB, 'if name == "hex" || lower() == "hex" {', 'if true {'],
  ['getEncodingOps: any name of seven units is utf16le', NB, 'if name == "utf16le" || lower() == "utf16le" {', 'if true {'],
  ['utf8Bytes: U+DBFF is no high surrogate', NC, 'case u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF:', 'case u >= 0xD800 && u < 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF:'],
  ['utf8Bytes: U+DC00 is no low surrogate', NC, 'case u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF:', 'case u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] > 0xDC00 && units[i+1] <= 0xDFFF:'],
  ['FromUnits: U+DC00 begins a pair', NU, 'if u >= 0xD800 && u <= 0xDBFF && i+1 < len(units)', 'if u >= 0xD800 && u <= 0xDC00 && i+1 < len(units)'],
  ['NewUint8Array: another error past the limit', JX, '\t\tif n > maxTypedArrayLength {\n\t\t\tpanic(&jsvalue.RangeError{Message: "Array buffer allocation failed"})\n\t\t}\n\t\treturn bytesView(make([]byte, int(n)))', '\t\tif n > maxTypedArrayLength {\n\t\t\tpanic(&jsvalue.RangeError{Message: "Invalid array length"})\n\t\t}\n\t\treturn bytesView(make([]byte, int(n)))'],
  ['Uint8ArrayOf: a length left out is 0', JX, '\tif jsvalue.IsUndefined(length) {\n\t\treturn nodebuf.Uint8View(buffer, offset, nil)\n\t}\n', ''],
  ['OwnKeys: a host object\'s values read', JX, '\tcase js.Keyser:\n\t\tif jsvalue.IsNull(v) {\n\t\t\treturn nil\n\t\t}\n\t\treturn x.Keys()\n\t}\n\tkeys, _, _, _ := OwnEnumerable(v)', '\t}\n\tkeys, _, _, _ := OwnEnumerable(v)'],
  ['parse: the case of a scheme\'s later letters kept', UR, "\t\t\tif isAlpha(c) || isDigit(c) || c == '+' || c == '-' || c == '.' {\n\t\t\t\tbuffer = append(buffer, toLower(c))", "\t\t\tif isAlpha(c) || isDigit(c) || c == '+' || c == '-' || c == '.' {\n\t\t\t\tbuffer = append(buffer, c)"],
  ['usv: U+D800 is no high surrogate', UR, 'if u >= 0xD800 && u <= 0xDBFF && i+1 < len(out)', 'if u > 0xD800 && u <= 0xDBFF && i+1 < len(out)'],
  ['usv: U+DC00 is no low surrogate', UR, 'i+1 < len(out) && out[i+1] >= 0xDC00', 'i+1 < len(out) && out[i+1] > 0xDC00'],
  ['usv: U+DC00 begins a pair', UR, 'if u >= 0xD800 && u <= 0xDBFF && i+1 < len(out)', 'if u >= 0xD800 && u <= 0xDC00 && i+1 < len(out)'],
  ['usv: a pair at the end is two lone surrogates', UR, 'u <= 0xDBFF && i+1 < len(out) &&', 'u <= 0xDBFF && i+2 < len(out) &&'],
  ['isDigit: 9 is no digit', UR, "func isDigit(c rune) bool { return c >= '0' && c <= '9' }", "func isDigit(c rune) bool { return c >= '0' && c < '9' }"],
  ['isAlpha: z is no letter', UR, "return c >= 'a' && c <= 'z' ||", "return c >= 'a' && c < 'z' ||"],
  ['isAlpha: Z is no letter', UR, "|| c >= 'A' && c <= 'Z' }", "|| c >= 'A' && c < 'Z' }"],
  ['toLower: Z kept', UR, "\tif c >= 'A' && c <= 'Z' {\n\t\treturn c + 32", "\tif c >= 'A' && c < 'Z' {\n\t\treturn c + 32"],
  ['file host: a drive letter is a host', UR, '\t\t\t\tcase isWindowsDriveLetter(buffer):\n\t\t\t\t\tstate = "path"', '\t\t\t\tcase false:\n\t\t\t\t\tstate = "path"'],
  ['isForbiddenDomain: U+001F taken', UR, 'isForbiddenHost(c) || c <= 0x1F ||', 'isForbiddenHost(c) || c < 0x1F ||'],
  ['userinfoSet: [ not escaped', UR, "(c >= '[' && c <= '^')", "(c > '[' && c <= '^')"],
  ['userinfoSet: ] not escaped', UR, "(c >= '[' && c <= '^')", "(c >= '[' && c < ']')"],
  ['Field.Remove: a typed array has no filter', HF, '\tif a := typedArray(f.Values); a != nil {\n\t\tsize :=', '\tif a := typedArray(f.Values); a != nil && false {\n\t\tsize :='],
  ['Field.Remove: a typed array\'s elements taken for bytes', HF, 'size := a.Kind().BytesPerElement()', 'size := a.Kind().BytesPerElement() / a.Kind().BytesPerElement()'],
  ['Field.Remove: what is kept of a typed array is a Uint8Array', HF, 'f.Values = jsvalue.NewTypedArray(a.Kind(), jsvalue.NewArrayBuffer(kept), 0)', 'f.Values = jsvalue.NewTypedArray(jsvalue.Uint8Array, jsvalue.NewArrayBuffer(kept), 0)'],
  ['includes: a typed array has no includes', HF, '\tif typedArray(v) != nil {\n\t\treturn false\n\t}\n', ''],
  ['Field.ToString: an array from map has no join', HF, '\tif items, ok := arrayItems(mapped); ok {\n\t\treturn jsvalue.Join(items, ", ")\n\t}\n', ''],
  ['Field.ToString: a typed array from map has no join', HF, '\tif a := typedArray(mapped); a != nil {\n\t\tparts := make([]any, a.Length())\n\t\tfor i := range parts {\n\t\t\tparts[i] = a.At(i)\n\t\t}\n\t\treturn jsvalue.Join(parts, ", ")\n\t}\n', ''],
  ['Field.ToString: a typed array from map joined with commas only', HF, 'return jsvalue.Join(parts, ", ")', 'return jsvalue.Join(parts, ",")'],
  ['Field.ToString: the join\'s result made a string', HF, '\treturn jsx.CallMethod(mapped, "join", "this.values.map(...).join", ", ")\n}', '\treturn jsvalue.ToString(jsx.CallMethod(mapped, "join", "this.values.map(...).join", ", "))\n}'],
  ['NewField: a collection\'s values is the default', HF, 'if m := valuesMethod(options); m != nil && jsvalue.IsUndefined(f.Values) {', 'if m := valuesMethod(options); m != nil && false {'],
  ['valuesMethod: a Set\'s is a Map\'s', HF, '\t\t\treturn setValues\n', '\t\t\treturn mapValues\n'],
  ['valuesMethod: a typed array\'s is an array\'s', HF, '\tcase *jsvalue.TypedArray:\n\t\tif x != nil {\n\t\t\treturn typedArrayValues', '\tcase *jsvalue.TypedArray:\n\t\tif x != nil {\n\t\t\treturn arrayValues'],
  ['valuesMethod: a []byte has none', HF, '\tcase []byte:\n\t\treturn typedArrayValues', '\tcase []byte:\n\t\treturn nil'],
  ['Method: an object to typeof', HF, 'func (*Method) JSTypeOf() string { return "function" }', 'func (*Method) JSTypeOf() string { return "object" }'],
  ['Field.Has: no methods', HF, 'name == "values" || isMethod ||', 'name == "values" || (isMethod && false) ||'],
  ['Field: no get method', HF, '"get": func() any { return f.GetValues() },', '"got": func() any { return f.GetValues() },'],
  ['cloneQuery: a host object\'s values read twice', HH, '\tfor _, paramName := range jsx.OwnKeys(query) {', '\tkeys, _, _, _ := jsx.OwnEnumerable(query)\n\tfor _, paramName := range keys {'],
  ['HttpResponse.Has: no reason', HH, '\tcase "statusCode", "reason", "headers", "body":\n\t\treturn true\n\t}\n\treturn js.ObjectPrototypeNames[name]', '\tcase "statusCode", "headers", "body":\n\t\treturn true\n\t}\n\treturn js.ObjectPrototypeNames[name]'],
  ['HasOwnMessage: only the constructor\'s', PE, 'return e.hasMessage || e.props.Has("message")', 'return e.hasMessage'],
  ['DefaultClientConfiguration.Has: every name', TC, 'return name == "addChecksumAlgorithm" || name == "checksumAlgorithms" || js.ObjectPrototypeNames[name]', 'return true'],
  ['notIterable: a number without its value', QS, 'return "number " + jsvalue.ToString(v)', 'return "number"'],
  ['iterate: U+DC00 begins a pair', QS, '\t\t\tif units[i] >= 0xD800 && units[i] <= 0xDBFF && i+1 < len(units)', '\t\t\tif units[i] >= 0xD800 && units[i] <= 0xDC00 && i+1 < len(units)'],
  ['iterate: a typed array read one past its end', QS, '\t\t\tfor i := 0; i < n; i++ {\n\t\t\t\titems = append(items, jsx.Get(v, jsvalue.ToString(i)))', '\t\t\tfor i := 0; i <= n; i++ {\n\t\t\t\titems = append(items, jsx.Get(v, jsvalue.ToString(i)))'],
  // Added by the review's second scan (2026-12-10), which ran every single-token change the first had only sampled:
  // one entry for each kind of change it found no test for and that is no equivalent.
  ['base64Decode: the groups after a slow one counted in fives', NC, 'maxI = i + (srclen-i)/4*4', 'maxI = i + (srclen-i)/5*4'],
  ['base64DecodedSize: a string of one unit measured', NC, '\tif size < 2 {\n\t\treturn 0\n\t}\n', ''],
  ['TextDecoderDecode: an ArrayBuffer is empty', NC, '\t\t\tb = x.Bytes()\n', '\t\t\tb = x.Bytes()[:0]\n'],
  ['isBytes: a nil []byte is no bytes', NC, '\tcase []byte:\n\t\treturn true', '\tcase []byte:\n\t\treturn x != nil'],
  ['surrogateAt: ED C0 begins a surrogate', NU, 's[i+1] >= 0xA0 && s[i+1] <= 0xBF', 's[i+1] >= 0xA0 && s[i+1] <= 0xC0'],
  ['Uint8View: a view at the buffer\'s end refused', NB, 'if bufferLength-offset < 0 {', 'if bufferLength-offset <= 0 {'],
  ['Uint8View: a negative length taken', NB, 'if n < 0 || n > maxIndex || offset+n > bufferLength {', 'if n > maxIndex || offset+n > bufferLength {'],
  ['FromArrayBuffer: a length left out is 0', NB, '\tif jsvalue.IsUndefined(length) {\n\t\treturn Uint8View(buffer, offset, nil)\n\t}\n', ''],
  ['SetUint8: a negative index is in bounds', JX, 'if i < 0 || i > maxIndex {\n\t\tpanic(outside)', 'if i > maxIndex {\n\t\tpanic(outside)'],
  ['SetUint8: the index 2^53-1 refused before the value is read', JX, 'if i < 0 || i > maxIndex {\n\t\tpanic(outside)', 'if i < 0 || i >= maxIndex {\n\t\tpanic(outside)'],
  ['NewArrayBuffer: the length 2^53-1 is no length', JX, 'if n < 0 || n > maxIndex {\n\t\tpanic(&jsvalue.RangeError{Message: "Invalid array buffer length"})', 'if n < 0 || n >= maxIndex {\n\t\tpanic(&jsvalue.RangeError{Message: "Invalid array buffer length"})'],
  ['ForEach: every other element of a typed array', JX, 'for k := 0; k < x.Length(); k++ {\n\t\t\t\tfn(x.At(k), float64(k), x)', 'for k := 0; k < x.Length(); k += 2 {\n\t\t\t\tfn(x.At(k), float64(k), x)'],
  ['ForEach: an object\'s forEach gives its third argument twice', JX, 'fn(at(0), at(1), at(2))', 'fn(at(0), at(2), at(2))'],
  ['ForEach: an array walked one past the length it had', JX, '\t\t\tfor k := 0; k < n; k++ {\n\t\t\t\tif k < x.Len() {', '\t\t\tfor k := 0; k <= n; k++ {\n\t\t\t\tif k < x.Len() {'],
  ['Get: a nil DataView is not null', JX, '\tcase *jsvalue.DataView:\n\t\tif x == nil {\n\t\t\tpanic(js.ReadError(nil, key))\n\t\t}\n', '\tcase *jsvalue.DataView:\n'],
  ['parseIPv4: a part of 255 before the last refused', UR, '\t\tif n > 255 {', '\t\tif n >= 255 {'],
  ['parseIPv6: an IPv4 piece of 255 refused', UR, 'if ipv4Piece > 255 {', 'if ipv4Piece >= 255 {'],
  ['parseIPv6: ":" alone read past its end', UR, "if p+1 >= len(in) || in[p+1] != ':' {", "if p+1 > len(in) || in[p+1] != ':' {"],
  ['parseIPv6: "::" after a piece stands for none', UR, '\t\t\tp++\n\t\t\tpieceIndex++\n\t\t\tcompress = pieceIndex\n\t\t\tcontinue', '\t\t\tp++\n\t\t\tcompress = pieceIndex\n\t\t\tcontinue'],
  ['parseIPv6: any character between IPv4 pieces', UR, "if c() == '.' && numbersSeen < 4 {", "if c() == '.' || numbersSeen < 4 {"],
  ['parseIPv6: a fifth IPv4 piece read', UR, "if c() == '.' && numbersSeen < 4 {", "if c() == '.' && numbersSeen < 5 {"],
  ['parseIPv6: a ":" may end the address', UR, '\t\t\tp++\n\t\t\tif c() == -1 {\n\t\t\t\treturn address, false\n\t\t\t}\n', '\t\t\tp++\n'],
  ['usv: a lone U+DFFF kept', UR, '\t\tif u >= 0xD800 && u <= 0xDFFF {\n\t\t\tout[i] = 0xFFFD', '\t\tif u >= 0xD800 && u < 0xDFFF {\n\t\t\tout[i] = 0xFFFD'],
  ['usv: any unit from U+DC00 ends a pair', UR, 'out[i+1] >= 0xDC00 && out[i+1] <= 0xDFFF {\n\t\t\ti++', 'out[i+1] >= 0xDC00 {\n\t\t\ti++'],
  ['usv: the first unit not looked at', UR, '\tfor i := 0; i < len(out); i++ {\n\t\tu := out[i]', '\tfor i := 1; i < len(out); i++ {\n\t\tu := out[i]'],
  ['Unsupported: another text', UR, 'needs IDNA (UTS #46) processing, which is not ported', 'needs IDNA processing, which is not ported'],
  ['iterate: any unit from U+DC00 ends a pair', QS, 'units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {\n\t\t\t\tn = 2', 'units[i+1] >= 0xDC00 {\n\t\t\t\tn = 2'],
  ['ProviderError: an assigned stack not kept', PE, 'e.stack, e.hasStack = value, true', 'e.stack, e.hasStack = value, false'],
  ['Chain: the caller\'s slice kept', PP, '\tproviders = append([]any(nil), providers...)\n\treturn func() *jspromise.Promise {\n\t\treturn async(q, func(ret, throw func(any)) {\n\t\t\tif len(providers) == 0 {', '\treturn func() *jspromise.Promise {\n\t\treturn async(q, func(ret, throw func(any)) {\n\t\t\tif len(providers) == 0 {'],
  ['HttpRequest.Get: no clone', HH, '\tcase "clone":\n\t\treturn func() any { return r.Clone() }\n', ''],
  ['HttpRequest.Has: no clone', HH, 'return name == "clone" || js.ObjectPrototypeNames[name]', 'return js.ObjectPrototypeNames[name]'],
];

const EQUIVALENT = [
  ['getEncodingOps: lengths in bytes', NB, 'switch len(Units(name)) {', 'switch len(name) {'],
  ['fromStringFast: a long string not sized', NB, '\tif length >= poolHalf {\n\t\tlength = byteLength(units, op)\n\t}', ''],
  ['base64ByteLength: one "=" dropped only', NB, '\tif n > 1 && units[n-1] == \'=\' {\n\t\tn--\n\t}\n', ''],
  ['base64ByteLength: four bytes a group', NB, 'return int(uint32(n*3) >> 2)', 'return int(uint32(n*4) >> 2)'],
  ['write: no limit', NB, '\tif len(b) > limit {\n\t\tb = b[:limit]\n\t}\n', ''],
  ['base64DecodedSize: no byte for a pair left over', NC, 'return size/4*3 + (size%4+1)/2', 'return size/4*3 + size%4/2'],
  ['base64DecodedSize: = not dropped', NC, "\tif units[size-1] == '=' {\n\t\tsize--\n\t\tif units[size-1] == '=' {\n\t\t\tsize--\n\t\t}\n\t}\n", ''],
  ['FromString: a falsy encoding given to Buffer.from', BF, '\tif jsvalue.Truthy(encoding) {\n\t\treturn nodebuf.FromString(s, encoding)\n\t}\n\treturn nodebuf.FromString(s, jsvalue.Undefined{})', '\treturn nodebuf.FromString(s, encoding)'],
  ['FromUtf8: from offset 0', U8, 'return jsx.Uint8ArrayOf(buf.Buffer(), float64(buf.ByteOffset()), float64(buf.ByteLength())/1)', 'return jsx.Uint8ArrayOf(buf.Buffer(), 0.0, float64(buf.ByteLength())/1)'],
  ['parseIPv4Number: upper-case hexadecimal digits are 0', UR, "\t\t\td = uint64(c-'A') + 10\n", '\t\t\td = 0\n'],
  ['parseIPv4Number: no 0X prefix', UR, 's[:2] == "0x" || s[:2] == "0X"', 's[:2] == "0x"'],
  ['userinfoSet: ^ left to the path set', UR, "(c >= '[' && c <= '^')", "(c >= '[' && c < '^')"],
];

// test runs the tests of the packages under the default build and, when they pass, under the development one: the
// verdict is "caught" when a test of either fails (go test prints "--- FAIL" for it, also when the test panics) or the
// test binary panics before a test runs, "BUILD ERROR" when either does not build, "TIMEOUT" when the tests' timeout
// ended a run, "ENDED WITHOUT A FAILING TEST" when a run ended with an error and neither (its binary was ended from
// outside, died of a fatal error of the Go runtime, or printed more than the buffer holds), and "survived" otherwise.
function test() {
  for (const tags of [[], ['-tags', 'npmgo_development']]) {
    const r = spawnSync('go', ['test', ...tags, ...PACKAGES, '-count=1', '-failfast', '-timeout=240s'],
      { cwd: root, encoding: 'utf8', maxBuffer: 1 << 26 });
    const out = (r.stdout || '') + (r.stderr || '');
    if (/\[build failed\]|\[setup failed\]/.test(out)) {
      console.log(out.split('\n').filter(line => /\.go:\d+:\d+: /.test(line)).slice(0, 6).join('\n'));
      return 'BUILD ERROR';
    }
    if (/^panic: test timed out/m.test(out)) return 'TIMEOUT';
    if (r.error || r.status !== 0) return /^\s*--- FAIL|^panic: /m.test(out) ? 'caught' : 'ENDED WITHOUT A FAILING TEST';
  }
  return 'survived';
}

const only = process.argv[2] && new RegExp(process.argv[2]);
let failures = 0;
let caught = 0;
let applied = 0;
for (const [list, wantCaught] of [[MUTATIONS, true], [EQUIVALENT, false]]) {
  for (const [name, file, ...pairs] of list) {
    if (only && !only.test(name)) continue;
    const full = path.join(root, file);
    let changed = fs.readFileSync(full, 'utf8').replace(/\r\n/g, '\n');
    let applies = true;
    for (let p = 0; p < pairs.length; p += 2) {
      const at = changed.indexOf(pairs[p]);
      if (at < 0) {
        applies = false;
        break;
      }
      changed = changed.slice(0, at) + pairs[p + 1] + changed.slice(at + pairs[p].length);
    }
    let verdict;
    if (!applies) {
      verdict = 'NOT APPLIED (text not found)';
    } else if (process.env.MUTATE_CHECK === '1') {
      verdict = 'applies';
    } else {
      fs.writeFileSync(full, changed);
      try {
        verdict = test();
      } finally {
        spawnSync('git', ['checkout', '--', file], { cwd: root });
      }
    }
    const good = verdict === 'applies' || (wantCaught ? verdict === 'caught' : verdict === 'survived');
    if (verdict === 'applies') applied++;
    if (good && wantCaught && verdict === 'caught') caught++;
    if (!good) failures++;
    const label = wantCaught || verdict === 'applies' ? verdict
      : verdict === 'survived' ? 'survived (equivalent)' : verdict + ' (claimed equivalent!)';
    // The time a verdict was reached, so that a test binary the watchdog ended can be matched to its mutation.
    console.log(`${(good ? label : label.toUpperCase()).padEnd(36)} ${name}  [${new Date().toTimeString().slice(0, 8)}]`);
  }
}
const after = spawnSync('git', ['status', '--porcelain'], { cwd: root, encoding: 'utf8' });
console.log('working tree after: ' + (after.stdout.trim() || 'clean'));
const mutations = MUTATIONS.filter(m => !only || only.test(m[0])).length;
const equivalent = EQUIVALENT.filter(m => !only || only.test(m[0])).length;
if (process.env.MUTATE_CHECK === '1') {
  console.log(`MUTATE_CHECK: no tests were run; ${applied} of ${mutations + equivalent} changes apply (${mutations} mutations, ${equivalent} claimed equivalent); ${failures} do not`);
} else {
  console.log(`${caught} of ${mutations} mutations caught; ${equivalent} changes claimed equivalent; ${failures} unexpected`);
}
process.exitCode = failures ? 1 : 0;
