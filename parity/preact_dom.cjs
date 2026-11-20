// A small deterministic DOM for the preact parity oracle (parity/oracle_preact.cjs). Its Go twin is
// internal/preactspec/dom.go: both implement the same behaviour, from the same property schema
// (parity/preact/dom.json), and record the same trace lines.
//
// Every node is a Proxy over an internal record, so that each property read, write and `in` check goes through
// one place, as in the Go twin (whose nodes implement preact's Get / Set / Has protocol). The trace records:
//   - every mutation: element and text creation, insertBefore / appendChild / removeChild, setAttribute /
//     removeAttribute, writes of the schema's properties (and of data, innerHTML, textContent, style), and
//     add/removeEventListener (listeners are named L1, L2, ... in the order they are first seen);
//   - every `in` check on a node ("#5 has value: true");
//   - reads of value, checked, innerHTML and data ("#5.value -> \"x\"").
// Structural reads (parentNode, nextSibling, childNodes, ...) and preact's own properties on nodes (__k, l) are
// not recorded. Nodes are named #1, #2, ... in creation order (the document's html and body come first).
//
// Written for this project (MIT, Copyright (c) 2026 npmgo contributors).
'use strict';

const XHTML = 'http://www.w3.org/1999/xhtml';
const RECORDED_GETS = new Set(['value', 'checked', 'innerHTML', 'data']);

function makeDOM(schema, rec, enc) {
  let nextId = 1;
  const byProxy = new WeakMap();
  const eventProxies = new WeakSet();
  const listenerIds = new Map();
  let nextListener = 1;

  const nodeSet = new Set(schema.node);
  const charSet = new Set(schema.characterData);
  const elemSet = new Set(schema.element);
  const eventSet = new Set(schema.events);

  const domError = (name, message) => new DOMException(message, name);
  const str = v => {
    if (typeof v === 'symbol') throw new TypeError('Cannot convert a Symbol value to a string');
    return String(v);
  };
  const ref = n => (n ? '#' + n.id : 'null');
  const lid = fn => {
    if (!listenerIds.has(fn)) listenerIds.set(fn, 'L' + nextListener++);
    return listenerIds.get(fn);
  };
  const validName = s => /^[A-Za-z_:\u0080-￿][A-Za-z0-9_:.\-\u0080-￿]*$/.test(s);
  const asciiLower = s => s.replace(/[A-Z]/g, c => c.toLowerCase());
  const isHTML = n => n.ns === XHTML;

  // --- node records
  function make(kind, extra) {
    const n = Object.assign({ id: nextId++, kind, parent: null, children: [], expando: new Map(), listeners: [] }, extra);
    n.proxy = new Proxy(n, handler);
    byProxy.set(n.proxy, n);
    return n;
  }
  const px = n => (n ? n.proxy : null);
  const nodeOf = p => (p !== null && p !== undefined ? byProxy.get(p) : undefined);
  function needNode(p, method) {
    const n = nodeOf(p);
    if (!n) throw new TypeError(`Failed to execute '${method}' on 'Node': parameter 1 is not of type 'Node'.`);
    return n;
  }
  function makeElement(ns, name) {
    const n = make('element', { ns, localName: name, attrs: [], style: [], html: null, state: new Map() });
    n.styleProxy = makeStyle(n);
    if (isHTML(n) && name === 'template') n.content = make('fragment', {});
    return n;
  }
  const nodeType = n => ({ element: 1, text: 3, comment: 8, document: 9, fragment: 11 })[n.kind];

  // --- schema properties
  function propKind(n, name) {
    if (n.kind !== 'element') return undefined;
    if (isHTML(n)) {
      const tag = schema.tags[n.localName];
      if (tag && Object.prototype.hasOwnProperty.call(tag, name)) return tag[name];
      if (Object.prototype.hasOwnProperty.call(schema.html, name)) return schema.html[name];
    } else if (Object.prototype.hasOwnProperty.call(schema.other, name)) {
      return schema.other[name];
    }
    if (eventSet.has(name)) return 'handler';
    return undefined;
  }
  const attrIndex = (n, name) => n.attrs.findIndex(a => a.name === name);
  const getAttr = (n, name) => {
    const i = attrIndex(n, name);
    return i < 0 ? null : n.attrs[i].value;
  };
  function putAttr(n, name, value) {
    const i = attrIndex(n, name);
    if (i < 0) n.attrs.push({ name, value });
    else n.attrs[i].value = value;
    if (name === 'style') n.style = parseCss(value);
  }
  function dropAttr(n, name) {
    const i = attrIndex(n, name);
    if (i >= 0) n.attrs.splice(i, 1);
    if (name === 'style') n.style = [];
  }
  function intAttr(s, def) {
    if (s === null) return def;
    const m = /^\s*([+-]?\d+)/.exec(s);
    return m ? Number(m[1]) : def;
  }
  function toLong(v) {
    const x = Number(v);
    if (!Number.isFinite(x)) return 0;
    return Math.trunc(x) | 0;
  }
  function readKind(n, kind) {
    const [k, a, b] = kind.split(':');
    switch (k) {
      case 'str': { const v = getAttr(n, a); return v === null ? '' : v; }
      case 'bool': return getAttr(n, a) !== null;
      case 'num': return intAttr(getAttr(n, a), Number(b));
      case 'value':
        if (n.state.has('value')) return n.state.get('value');
        if (n.localName === 'input') { const v = getAttr(n, 'value'); return v === null ? '' : v; }
        return '';
      case 'checked': return n.state.has('checked') ? n.state.get('checked') : getAttr(n, 'checked') !== null;
      case 'selected': return n.state.has('selected') ? n.state.get('selected') : getAttr(n, 'selected') !== null;
      case 'fvalue': {
        if (n.state.has('value')) return n.state.get('value');
        const v = getAttr(n, 'value');
        const x = v === null ? NaN : parseFloat(v);
        return Number.isFinite(x) ? x : 0;
      }
      case 'size': return n.state.has('size') ? n.state.get('size') : intAttr(getAttr(n, 'size'), 20);
      case 'ro': return null;
      case 'content': return px(n.content);
      case 'bprop': return n.state.has(kind) ? n.state.get(kind) : a === 'true';
      case 'sprop': return n.state.has(kind) ? n.state.get(kind) : (a || '');
      case 'handler': return null;
    }
    throw new Error('bad kind ' + kind);
  }
  // writeKind applies a property assignment; it returns a note for the trace ('' normally).
  function writeKind(n, name, kind, v) {
    const [k, a, b] = kind.split(':');
    switch (k) {
      case 'str': putAttr(n, a, str(v)); return '';
      case 'bool': if (v) putAttr(n, a, ''); else dropAttr(n, a); return '';
      case 'num': putAttr(n, a, String(toLong(v))); return '';
      case 'value': n.state.set('value', v === null || v === undefined ? '' : str(v)); return '';
      case 'checked': n.state.set('checked', !!v); return '';
      case 'selected': n.state.set('selected', !!v); return '';
      case 'fvalue': {
        const x = Number(v);
        if (!Number.isFinite(x)) throw new TypeError(`Failed to set the 'value' property on '${a}': The provided double value is non-finite.`);
        n.state.set('value', x);
        return '';
      }
      case 'size': {
        const x = Number(v);
        const u = Number.isFinite(x) ? Math.trunc(x) >>> 0 : 0;
        if (u === 0) throw domError('IndexSizeError', `Failed to set the 'size' property on '${a}': The value provided is 0, which is an invalid size.`);
        n.state.set('size', u);
        return '';
      }
      case 'ro': return ' (ignored)';
      case 'content': return ' (ignored)';
      case 'bprop': n.state.set(kind, !!v); return '';
      case 'sprop': n.state.set(kind, str(v)); return '';
      case 'handler': n.state.set(kind + name, v); return '';
    }
    throw new Error('bad kind ' + kind);
  }

  // --- style declarations
  function kebab(name) {
    let s = name.replace(/[A-Z]/g, c => '-' + c.toLowerCase());
    if (/^(webkit|moz|ms|o)-/.test(s)) s = '-' + s;
    return s;
  }
  function parseCss(text) {
    const out = [];
    for (const part of text.split(';')) {
      const i = part.indexOf(':');
      if (i < 0) continue;
      const name = part.slice(0, i).trim();
      const value = part.slice(i + 1).trim();
      if (name === '' || value === '') continue;
      const j = out.findIndex(d => d[0] === name);
      if (j >= 0) out[j][1] = value;
      else out.push([name, value]);
    }
    return out;
  }
  const cssText = n => n.style.map(([k, v]) => `${k}: ${v};`).join(' ');
  function syncStyleAttr(n) {
    const i = attrIndex(n, 'style');
    const text = cssText(n);
    if (i >= 0) n.attrs[i].value = text;
    else if (n.style.length) n.attrs.push({ name: 'style', value: text });
  }
  function setDecl(n, name, value) {
    const j = n.style.findIndex(d => d[0] === name);
    if (value === '') {
      if (j >= 0) n.style.splice(j, 1);
    } else if (j >= 0) n.style[j][1] = value;
    else n.style.push([name, value]);
    syncStyleAttr(n);
  }
  function makeStyle(n) {
    const target = {};
    return new Proxy(target, {
      get(_, name) {
        if (typeof name === 'symbol') return undefined;
        if (name === 'cssText') return cssText(n);
        if (name === 'setProperty') {
          return (prop, value) => {
            const p = str(prop), v = value === null || value === undefined ? '' : str(value);
            rec(`${ref(n)}.style.setProperty(${enc(prop)}, ${enc(value)})`);
            setDecl(n, p, v.trim());
          };
        }
        if (name === 'getPropertyValue') return prop => { const d = n.style.find(x => x[0] === str(prop)); return d ? d[1] : ''; };
        const d = n.style.find(x => x[0] === kebab(name));
        return d ? d[1] : '';
      },
      set(_, name, value) {
        if (typeof name === 'symbol') return true;
        rec(`${ref(n)}.style.${name} = ${enc(value)}`);
        if (name === 'cssText') {
          n.style = parseCss(value === null || value === undefined ? '' : str(value));
          syncStyleAttr(n);
          return true;
        }
        setDecl(n, kebab(name), (value === null || value === undefined ? '' : str(value)).trim());
        return true;
      },
      has(_, name) { return name === 'cssText' || name === 'setProperty' || name === 'getPropertyValue'; },
    });
  }

  // --- tree operations
  function contains(a, b) {
    for (let x = b; x; x = x.parent) if (x === a) return true;
    return false;
  }
  function detach(n) {
    if (n.parent) {
      const list = n.parent.children;
      list.splice(list.indexOf(n), 1);
      n.parent = null;
    }
  }
  function insertBefore(p, node, refNode) {
    if (contains(node, p)) throw domError('HierarchyRequestError', "Failed to execute 'insertBefore' on 'Node': The new child element contains the parent.");
    if (refNode && refNode.parent !== p) throw domError('NotFoundError', "Failed to execute 'insertBefore' on 'Node': The node before which the new node is to be inserted is not a child of this node.");
    if (refNode === node) refNode = sibling(node, 1);
    detach(node);
    const i = refNode ? p.children.indexOf(refNode) : p.children.length;
    p.children.splice(i, 0, node);
    node.parent = p;
    p.html = null;
  }
  function sibling(n, d) {
    if (!n.parent) return null;
    const list = n.parent.children;
    return list[list.indexOf(n) + d] || null;
  }
  function removeAllChildren(n) {
    for (const c of n.children) c.parent = null;
    n.children = [];
    n.html = null;
  }
  function textContent(n) {
    if (n.kind === 'text' || n.kind === 'comment') return n.data;
    if (n.kind === 'document') return null;
    return n.children.filter(c => c.kind !== 'comment').map(textContent).join('');
  }

  // --- the methods of nodes
  function method(n, name) {
    switch (name) {
      case 'insertBefore':
        return function (node, refNode) {
          const c = needNode(node, 'insertBefore');
          const r = refNode === null || refNode === undefined ? null : needNode(refNode, 'insertBefore');
          rec(`${ref(n)}.insertBefore(${ref(c)}, ${ref(r)})`);
          insertBefore(n, c, r);
          return node;
        };
      case 'appendChild':
        return function (node) {
          const c = needNode(node, 'appendChild');
          rec(`${ref(n)}.appendChild(${ref(c)})`);
          insertBefore(n, c, null);
          return node;
        };
      case 'removeChild':
        return function (node) {
          const c = needNode(node, 'removeChild');
          rec(`${ref(n)}.removeChild(${ref(c)})`);
          if (c.parent !== n) throw domError('NotFoundError', "Failed to execute 'removeChild' on 'Node': The node to be removed is not a child of this node.");
          detach(c);
          return node;
        };
      case 'contains': return node => { const c = nodeOf(node); return !!c && contains(n, c); };
      case 'hasChildNodes': return () => n.children.length > 0;
      case 'setAttribute':
        return function (name, value) {
          rec(`${ref(n)}.setAttribute(${enc(name)}, ${enc(value)})`);
          let nm = str(name);
          if (!validName(nm)) throw domError('InvalidCharacterError', `Failed to execute 'setAttribute' on 'Element': '${nm}' is not a valid attribute name.`);
          if (isHTML(n)) nm = asciiLower(nm);
          putAttr(n, nm, str(value));
        };
      case 'removeAttribute':
        return function (name) {
          rec(`${ref(n)}.removeAttribute(${enc(name)})`);
          let nm = str(name);
          if (isHTML(n)) nm = asciiLower(nm);
          dropAttr(n, nm);
        };
      case 'getAttribute': return name => getAttr(n, isHTML(n) ? asciiLower(str(name)) : str(name));
      case 'hasAttribute': return name => getAttr(n, isHTML(n) ? asciiLower(str(name)) : str(name)) !== null;
      case 'addEventListener':
        return function (type, fn, capture) {
          const c = !!capture;
          rec(`${ref(n)}.addEventListener(${enc(type)}, ${lid(fn)}, ${c})`);
          const t = str(type);
          if (!n.listeners.some(l => l.type === t && l.fn === fn && l.capture === c)) n.listeners.push({ type: t, fn, capture: c, removed: false });
        };
      case 'removeEventListener':
        return function (type, fn, capture) {
          const c = !!capture;
          rec(`${ref(n)}.removeEventListener(${enc(type)}, ${lid(fn)}, ${c})`);
          const t = str(type);
          const i = n.listeners.findIndex(l => l.type === t && l.fn === fn && l.capture === c);
          if (i >= 0) { n.listeners[i].removed = true; n.listeners.splice(i, 1); }
        };
      case 'dispatchEvent': return ev => dispatchEvent(n, ev);
    }
    return undefined;
  }
  const NODE_METHODS = new Set(['insertBefore', 'appendChild', 'removeChild', 'contains', 'hasChildNodes']);
  const ELEMENT_METHODS = new Set(['setAttribute', 'removeAttribute', 'getAttribute', 'hasAttribute', 'addEventListener', 'removeEventListener', 'dispatchEvent']);

  function hasProp(n, name) {
    if (n.kind === 'document') return ['documentElement', 'body', 'createElementNS', 'createElement', 'createTextNode', 'createComment', 'nodeType'].includes(name) || n.expando.has(name);
    if (nodeSet.has(name) || n.expando.has(name)) return true;
    if (n.kind === 'text' || n.kind === 'comment') return charSet.has(name);
    if (n.kind === 'element') return elemSet.has(name) || propKind(n, name) !== undefined;
    return false;
  }

  function getProp(n, name) {
    if (NODE_METHODS.has(name) || (n.kind === 'element' && ELEMENT_METHODS.has(name))) return method(n, name);
    switch (name) {
      case 'nodeType': return nodeType(n);
      case 'nodeName':
        return { element: n.localName && (isHTML(n) ? n.localName.toUpperCase() : n.localName), text: '#text', comment: '#comment', document: '#document', fragment: '#document-fragment' }[n.kind];
      case 'parentNode': return px(n.parent);
      case 'childNodes': return n.children.map(px);
      case 'firstChild': return px(n.children[0] || null);
      case 'lastChild': return px(n.children[n.children.length - 1] || null);
      case 'nextSibling': return px(sibling(n, 1));
      case 'previousSibling': return px(sibling(n, -1));
      case 'ownerDocument': return n.kind === 'document' ? null : documentNode.proxy;
      case 'textContent': return textContent(n);
      case 'isConnected': return contains(documentNode, n);
    }
    if (n.kind === 'document') {
      if (name === 'documentElement') return px(htmlNode);
      if (name === 'body') return px(bodyNode);
    }
    if (n.kind === 'text' || n.kind === 'comment') {
      if (name === 'data' || name === 'nodeValue') return n.data;
      if (name === 'length') return n.data.length;
    }
    if (n.kind === 'element') {
      switch (name) {
        case 'localName': return n.localName;
        case 'tagName': return isHTML(n) ? n.localName.toUpperCase() : n.localName;
        case 'namespaceURI': return n.ns;
        case 'attributes': return n.attrs.map(a => ({ name: a.name, value: a.value }));
        case 'style': return n.styleProxy;
        case 'innerHTML': return n.html !== null && n.children.length === 0 ? n.html : n.children.map(serialize).join('');
        case 'children': return n.children.filter(c => c.kind === 'element').map(px);
      }
      const kind = propKind(n, name);
      if (kind !== undefined) return readKind(n, kind);
    }
    return n.expando.has(name) ? n.expando.get(name) : undefined;
  }

  function setProp(n, name, value) {
    if (n.kind === 'text' || n.kind === 'comment') {
      if (name === 'data' || name === 'nodeValue' || name === 'textContent') {
        rec(`${ref(n)}.${name} = ${enc(value)}`);
        n.data = value === null ? '' : str(value);
        return;
      }
    }
    if (n.kind === 'element') {
      if (name === 'innerHTML') {
        rec(`${ref(n)}.innerHTML = ${enc(value)}`);
        removeAllChildren(n);
        n.html = value === null ? '' : str(value);
        return;
      }
      if (name === 'textContent') {
        rec(`${ref(n)}.textContent = ${enc(value)}`);
        const text = value === null || value === undefined ? '' : str(value);
        removeAllChildren(n);
        if (text !== '') {
          const t = make('text', { data: text });
          insertBefore(n, t, null);
        }
        return;
      }
      if (name === 'style') {
        rec(`${ref(n)}.style = ${enc(value)}`);
        n.style = parseCss(value === null ? '' : str(value));
        syncStyleAttr(n);
        return;
      }
      const kind = propKind(n, name);
      if (kind !== undefined) {
        let note;
        try {
          note = writeKind(n, name, kind, value);
        } catch (e) {
          rec(`${ref(n)}.${name} = ${enc(value)} (throws)`);
          throw e;
        }
        rec(`${ref(n)}.${name} = ${enc(value)}${note}`);
        return;
      }
      if (elemSet.has(name) || nodeSet.has(name)) {
        rec(`${ref(n)}.${name} = ${enc(value)} (ignored)`);
        return;
      }
    }
    n.expando.set(name, value);
  }

  const handler = {
    get(n, name) {
      if (typeof name === 'symbol') {
        if (name === Symbol.toPrimitive) return () => `[object ${nodeClass(n)}]`;
        return undefined;
      }
      if (name === 'toString') return () => `[object ${nodeClass(n)}]`;
      if (name === 'constructor') return Object; // a real node has a constructor: preact does not take it for a vnode
      const v = getProp(n, name);
      if (RECORDED_GETS.has(name) && n.kind !== 'document' && !n.expando.has(name)) rec(`${ref(n)}.${name} -> ${enc(v)}`);
      return v;
    },
    set(n, name, value) {
      if (typeof name === 'symbol') return true;
      setProp(n, name, value);
      return true;
    },
    has(n, name) {
      if (typeof name === 'symbol') return false;
      const r = hasProp(n, name);
      if (n.kind !== 'document') rec(`${ref(n)} has ${name}: ${r}`);
      return r;
    },
  };

  function nodeClass(n) {
    switch (n.kind) {
      case 'text': return 'Text';
      case 'comment': return 'Comment';
      case 'document': return 'HTMLDocument';
      case 'fragment': return 'DocumentFragment';
    }
    return isHTML(n) ? 'HTMLElement' : 'Element';
  }

  // --- events
  const EVENT_FIELDS = ['type', 'bubbles', 'cancelable', 'target', 'currentTarget', 'eventPhase', 'defaultPrevented', 'cancelBubble', 'timeStamp', 'isTrusted'];
  function makeEvent(type, init) {
    const ev = { type, bubbles: init.bubbles !== false, cancelable: !!init.cancelable, target: null, currentTarget: null, eventPhase: 0, defaultPrevented: false, stop: false, stopImmediate: false, expando: new Map() };
    for (const [k, v] of init.props || []) ev.expando.set(k, v);
    const methods = {
      stopPropagation() { ev.stop = true; },
      stopImmediatePropagation() { ev.stop = true; ev.stopImmediate = true; },
      preventDefault() { if (ev.cancelable) ev.defaultPrevented = true; },
    };
    ev.proxy = new Proxy(ev, {
      get(_, name) {
        if (typeof name === 'symbol') return undefined;
        if (Object.prototype.hasOwnProperty.call(methods, name)) return methods[name];
        switch (name) {
          case 'type': case 'bubbles': case 'cancelable': case 'eventPhase': case 'defaultPrevented': return ev[name];
          case 'target': return px(ev.target);
          case 'currentTarget': return px(ev.currentTarget);
          case 'cancelBubble': return ev.stop;
          case 'timeStamp': return 0;
          case 'isTrusted': return false;
        }
        return ev.expando.has(name) ? ev.expando.get(name) : undefined;
      },
      set(_, name, value) {
        if (typeof name === 'symbol') return true;
        rec(`event.${name} = ${enc(value)}`);
        if (name === 'cancelBubble') { if (value) ev.stop = true; return true; }
        if (EVENT_FIELDS.includes(name)) return true;
        ev.expando.set(name, value);
        return true;
      },
      has(_, name) { return EVENT_FIELDS.includes(name) || Object.prototype.hasOwnProperty.call(methods, name) || ev.expando.has(name); },
    });
    eventProxies.add(ev.proxy);
    return ev;
  }
  function invoke(n, ev, capture, phase) {
    ev.currentTarget = n;
    ev.eventPhase = phase;
    const list = n.listeners.filter(l => l.type === ev.type && l.capture === capture);
    for (const l of list) {
      if (l.removed) continue;
      if (ev.stopImmediate) break;
      rec(`${ref(n)} handles ${ev.type}${capture ? ' (capture)' : ''} with ${lid(l.fn)}`);
      try {
        l.fn.call(n.proxy, ev.proxy);
      } catch (e) {
        rec('listener throws ' + encErr(e));
      }
    }
  }
  let encErr = e => String(e);
  function dispatch(target, type, init) {
    const ev = makeEvent(type, init || {});
    rec(`dispatch ${type} on ${ref(target)}`);
    const path = [];
    for (let x = target; x; x = x.parent) path.push(x);
    ev.target = target;
    for (let i = path.length - 1; i >= 1 && !ev.stop; i--) invoke(path[i], ev, true, 1);
    if (!ev.stop) invoke(target, ev, true, 2);
    if (!ev.stop) invoke(target, ev, false, 2);
    if (ev.bubbles) for (let i = 1; i < path.length && !ev.stop; i++) invoke(path[i], ev, false, 3);
    ev.currentTarget = null;
    ev.eventPhase = 0;
    return !ev.defaultPrevented;
  }
  function dispatchEvent(n, evProxy) {
    throw new Error('dispatchEvent is driven by the cases (dispatch)');
  }

  // --- serialisation
  const escText = s => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  const escAttr = s => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;');
  function serialize(n) {
    switch (n.kind) {
      case 'text': return escText(n.data);
      case 'comment': return `<!--${n.data}-->`;
      case 'fragment': return n.children.map(serialize).join('');
    }
    const attrs = n.attrs.map(a => ` ${a.name}="${escAttr(a.value)}"`).join('');
    let inner = n.html !== null && n.children.length === 0 ? `{{${n.html}}}` : n.children.map(serialize).join('');
    if (n.content && n.content.children.length) inner += `{content:${serialize(n.content)}}`;
    return `<${n.localName}${attrs}>${inner}</${n.localName}>`;
  }

  // --- the document
  const documentNode = make('document', {});
  const docMethods = {
    createElementNS(ns, name, options) {
      const nm = str(name);
      let line = `create #${nextId} ${nm} in ${enc(ns)}`;
      if (options !== null && typeof options === 'object' && 'is' in options) line += ` is ${enc(options.is)}`;
      if (!validName(nm)) {
        rec(line + ' (throws)');
        throw domError('InvalidCharacterError', `Failed to execute 'createElementNS' on 'Document': The qualified name provided ('${nm}') is not a valid name.`);
      }
      rec(line);
      return makeElement(ns === null || ns === undefined ? null : str(ns), nm).proxy;
    },
    createElement(name) {
      let nm = str(name);
      rec(`create #${nextId} ${nm}`);
      if (!validName(nm)) throw domError('InvalidCharacterError', `Failed to execute 'createElement' on 'Document': The tag name provided ('${nm}') is not a valid name.`);
      return makeElement(XHTML, asciiLower(nm)).proxy;
    },
    createTextNode(data) {
      const d = str(data);
      rec(`text #${nextId} ${enc(d)}`);
      return make('text', { data: d }).proxy;
    },
    createComment(data) {
      const d = str(data);
      rec(`comment #${nextId} ${enc(d)}`);
      return make('comment', { data: d }).proxy;
    },
  };
  documentNode.proxy = new Proxy(documentNode, {
    get(n, name) {
      if (typeof name === 'symbol') return undefined;
      if (Object.prototype.hasOwnProperty.call(docMethods, name)) return docMethods[name];
      if (name === 'nodeType') return 9;
      if (name === 'documentElement') return px(htmlNode);
      if (name === 'body') return px(bodyNode);
      return n.expando.has(name) ? n.expando.get(name) : undefined;
    },
    set(n, name, value) { n.expando.set(name, value); return true; },
    has(n, name) { return hasProp(n, name); },
  });
  byProxy.set(documentNode.proxy, documentNode);
  nextId = 1;
  const htmlNode = makeElement(XHTML, 'html');
  const bodyNode = makeElement(XHTML, 'body');
  insertBefore(htmlNode, bodyNode, null);
  htmlNode.parent = documentNode;
  documentNode.children.push(htmlNode);

  // build makes a tree from a spec without recording: a string is a text node, {"#comment": text} a comment,
  // [tag, attrs, ...children] an element, where attrs is null or a list of [name, value] string pairs (the pair
  // ["ns", uri] puts the element in that namespace; otherwise an svg element is in the SVG namespace and any other
  // element in its parent's, or the XHTML namespace).
  function build(spec, ns) {
    if (typeof spec === 'string') return make('text', { data: spec });
    if (!Array.isArray(spec)) return make('comment', { data: spec['#comment'] });
    const [tag, attrs, ...children] = spec;
    const pairs = attrs || [];
    let space = null;
    for (const [k, v] of pairs) if (k === 'ns') space = v;
    if (space === null) space = tag === 'svg' ? 'http://www.w3.org/2000/svg' : ns || XHTML;
    const el = makeElement(space, tag);
    for (const [k, v] of pairs) if (k !== 'ns') putAttr(el, isHTML(el) ? asciiLower(k) : k, v);
    for (const c of children) insertBefore(el, build(c, space === XHTML ? undefined : space), null);
    return el;
  }

  return {
    document: documentNode.proxy,
    body: bodyNode,
    build,
    attach(n) { insertBefore(bodyNode, n, null); },
    nodeOf,
    isEvent: v => eventProxies.has(v),
    serialize: n => serialize(n),
    dispatch(target, type, init) { return dispatch(target, type, init); },
    setErrorEncoder(f) { encErr = f; },
    ref,
    find(root, id) {
      const walk = n => {
        if (n.kind === 'element' && getAttr(n, 'id') === id) return n;
        for (const c of n.children) { const r = walk(c); if (r) return r; }
        return null;
      };
      return walk(root);
    },
  };
}

module.exports = { makeDOM };
