// Copyright (c) 2015-present Jason Miller. MIT License; see LICENSE.
// Translated to Go by the npmgo contributors from preact 10.28.4, src/diff/children.js (the behaviour of
// dist/preact.js).

package preact

import (
	"github.com/gav4you/npmgo/internal/js"
	"github.com/gav4you/npmgo/internal/jsvalue"
)

// emptyArr is EMPTY_ARR as the old children of a vnode that has none.
var emptyArr []*VNode

// diffChildren diffs the children of a virtual node: renderResult are the new children, oldDom the DOM node
// new nodes are placed around (a node, null or undefined). It returns the next oldDom.
func diffChildren(
	parentDom Node,
	renderResult []any,
	newParentVNode *VNode,
	oldParentVNode *VNode,
	globalContext *jsvalue.Object,
	namespace any,
	excessDomChildren []Node,
	commitQueue *[]*Component,
	oldDom domValue,
	isHydrating bool,
	refQueue *[]any,
) domValue {
	var firstChildDom Node

	// This is a compression of oldParentVNode!=null && oldParentVNode != EMPTY_OBJ && oldParentVNode._children || EMPTY_ARR
	// as EMPTY_OBJ._children should be `undefined`.
	oldChildren := emptyArr
	if oldParentVNode != nil && HasChildren(oldParentVNode) {
		oldChildren = *oldParentVNode.Children
	}

	newChildrenLength := len(renderResult)

	oldDom = constructNewChildrenArray(newParentVNode, renderResult, oldChildren, oldDom, newChildrenLength)

	for i := 0; i < newChildrenLength; i++ {
		childVNode := (*newParentVNode.Children)[i]
		if childVNode == nil {
			continue
		}

		// At this point, constructNewChildrenArray has assigned _index to be the
		// matchingIndex for this VNode's oldVNode (or -1 if there is no oldVNode).
		oldVNode := emptyVNode
		if idx := childVNode.index(); idx != -1 {
			if idx >= 0 && idx < len(oldChildren) && oldChildren[idx] != nil {
				oldVNode = oldChildren[idx]
			}
		}

		// Update childVNode._index to its final index
		childVNode.setIndex(i)

		// Morph the old element into the new one, but don't append it to the dom yet
		result := diff(
			parentDom,
			childVNode,
			oldVNode,
			globalContext,
			namespace,
			excessDomChildren,
			commitQueue,
			oldDom,
			isHydrating,
			refQueue,
		)

		// Adjust DOM nodes
		newDom := childVNode.dom()
		if ref := childVNode.ref(); js.Truthy(ref) && !js.Loose(oldVNode.ref(), ref) {
			if oldRef := oldVNode.ref(); js.Truthy(oldRef) {
				applyRef(oldRef, nil, childVNode)
			}
			*refQueue = append(*refQueue, ref, childVNode.refValue(), childVNode)
		}

		if firstChildDom == nil && newDom != nil {
			firstChildDom = newDom
		}

		shouldPlace := childVNode.flags()&INSERT_VNODE != 0
		if shouldPlace || js.Same(oldVNode.childrenValue(), childVNode.childrenValue()) {
			oldDom = insert(childVNode, oldDom, parentDom, shouldPlace)
		} else if js.IsFunction(childVNode.typeOf()) && !result.undef {
			oldDom = result
		} else if newDom != nil {
			oldDom = domValue{n: getNode(newDom, "nextSibling")}
		}

		// Unset diffing flags
		childVNode.setFlags(childVNode.flags() &^ (INSERT_VNODE | MATCHED))
	}

	// firstChildDom is still undefined when no child has a DOM node
	newParentVNode.setDomValue(domValue{n: firstChildDom, undef: true})

	return oldDom
}

// constructNewChildrenArray turns the render result into newParentVNode._children (text and arrays become
// vnodes, vnodes used before are copied), matches each child with an old child and works out which need
// moving, and unmounts the old children that were not matched. It returns the next oldDom.
func constructNewChildrenArray(
	newParentVNode *VNode,
	renderResult []any,
	oldChildren []*VNode,
	oldDom domValue,
	newChildrenLength int,
) domValue {
	oldChildrenLength := len(oldChildren)
	remainingOldChildren := oldChildrenLength

	skew := 0

	children := make([]*VNode, newChildrenLength)
	newParentVNode.Children = &children
	for i := 0; i < newChildrenLength; i++ {
		raw := renderResult[i]
		var childVNode *VNode

		t := js.TypeOf(raw)
		if jsvalue.IsNullish(raw) || t == "boolean" || t == "function" {
			children[i] = nil
			continue
		} else if t == "string" || t == "number" || t == "bigint" {
			// If this newVNode is being reused (e.g. <div>{reuse}{reuse}</div>) in the same diff,
			// or we are rendering a component (e.g. setState) copy the oldVNodes so it can have
			// it's own DOM & etc. pointers
			childVNode = createVNode(nil, raw, nil, nil, nil)
			children[i] = childVNode
		} else if jsvalue.IsArray(raw) {
			childVNode = createVNode(Fragment, Obj("children", raw), nil, nil, nil)
			children[i] = childVNode
		} else if v, ok := raw.(*VNode); ok && v != nil && v.foreign == nil && v.Depth > 0 {
			// VNode is already in use, clone it. This can happen in the following
			// scenario:
			//   const reuse = <div />
			//   <div>{reuse}<span />{reuse}</div>
			var ref any
			if js.Truthy(v.Ref) {
				ref = v.Ref
			}
			childVNode = createVNode(v.Type, v.Props, v.Key, ref, v.Original)
			children[i] = childVNode
		} else if v, ok := raw.(*VNode); ok && v != nil {
			childVNode = v
			children[i] = childVNode
		} else {
			// Not a vnode: preact uses the value itself as one (diff then skips it, as its constructor is not
			// undefined).
			childVNode = foreignVNode(raw)
			children[i] = childVNode
		}

		skewedIndex := i + skew
		childVNode.setParent(newParentVNode)
		childVNode.setDepth(newParentVNode.Depth + 1)

		// Temporarily store the matchingIndex on the _index property so we can pull
		// out the oldVNode in diffChildren. We'll override this to the VNode's
		// final index after using this property to get the oldVNode
		matchingIndex := findMatchingIndex(childVNode, oldChildren, skewedIndex, remainingOldChildren)
		childVNode.setIndex(matchingIndex)

		var oldVNode *VNode
		if matchingIndex != -1 {
			oldVNode = oldChildren[matchingIndex]
			remainingOldChildren--
			if oldVNode != nil {
				oldVNode.setFlags(oldVNode.flags() | MATCHED)
			}
		}

		// Here, we define isMounting for the purposes of the skew diffing
		// algorithm. Nodes that are unsuspending are considered mounting and we detect
		// this by checking if oldVNode._original == null
		isMounting := oldVNode == nil || jsvalue.IsNullish(oldVNode.original())

		if isMounting {
			if matchingIndex == -1 {
				// When the array of children is growing we need to decrease the skew
				// as we are adding a new element to the array.
				// Example:
				// [1, 2, 3] --> [0, 1, 2, 3]
				// oldChildren   newChildren
				//
				// The new element is at index 0, so our skew is 0,
				// we need to decrease the skew as we are adding a new element.
				// The decrease will cause us to compare the element at position 1
				// with value 1 with the element at position 0 with value 0.
				//
				// A linear concept is applied when the array is shrinking,
				// if the length is unchanged we can assume that no skew
				// changes are needed.
				if newChildrenLength > oldChildrenLength {
					skew--
				} else if newChildrenLength < oldChildrenLength {
					skew++
				}
			}

			// If we are mounting a DOM VNode, mark it for insertion
			if !js.IsFunction(childVNode.typeOf()) {
				childVNode.setFlags(childVNode.flags() | INSERT_VNODE)
			}
		} else if matchingIndex != skewedIndex {
			// When we move elements around i.e. [0, 1, 2] --> [1, 0, 2]
			// --> we diff 1, we find it at position 1 while our skewed index is 0 and our skew is 0
			//     we set the skew to 1 as we found an offset.
			// --> we diff 0, we find it at position 0 while our skewed index is at 2 and our skew is 1
			//     this makes us increase the skew again.
			// --> we diff 2, we find it at position 2 while our skewed index is at 4 and our skew is 2
			//
			// this becomes an optimization question where currently we see a 1 element offset as an insertion
			// or deletion i.e. we optimize for [0, 1, 2] --> [9, 0, 1, 2]
			// while a more than 1 offset we see as a swap.
			// We could probably build heuristics for having an optimized course of action here as well, but
			// might go at the cost of some bytes.
			//
			// If we wanted to optimize for i.e. only swaps we'd just do the last two code-branches and have
			// only the first item be a re-scouting and all the others fall in their skewed counter-part.
			// We could also further optimize for swaps
			if matchingIndex == skewedIndex-1 {
				skew--
			} else if matchingIndex == skewedIndex+1 {
				skew++
			} else {
				if matchingIndex > skewedIndex {
					skew--
				} else {
					skew++
				}

				// Move this VNode's DOM if the original index (matchingIndex) doesn't
				// match the new skew index (i + new skew)
				// In the former two branches we know that it matches after skewing
				childVNode.setFlags(childVNode.flags() | INSERT_VNODE)
			}
		}
	}

	// Remove remaining oldChildren if there are any. Loop forwards so that as we
	// unmount DOM from the beginning of the oldChildren, we can adjust oldDom to
	// point to the next child, which needs to be the first DOM node that won't be
	// unmounted.
	if remainingOldChildren != 0 {
		for i := 0; i < oldChildrenLength; i++ {
			oldVNode := oldChildren[i]
			if oldVNode != nil && oldVNode.flags()&MATCHED == 0 {
				if sameNode(oldVNode.dom(), oldDom.n) {
					oldDom = domValue{n: getDomSibling(oldVNode)}
				}

				unmount(oldVNode, oldVNode, false)
			}
		}
	}

	return oldDom
}

// insert places the DOM nodes of parentVNode before oldDom when shouldPlace (and moves past them otherwise); it
// returns the next oldDom, which is undefined after a vnode whose _dom is (a child that is not a vnode). VNodes in
// nested suspended trees may be missing _children.
func insert(parentVNode *VNode, oldDom domValue, parentDom Node, shouldPlace bool) domValue {
	if js.IsFunction(parentVNode.typeOf()) {
		if parentVNode.foreign == nil && HasChildren(parentVNode) {
			children := parentVNode.Children
			for i := 0; i < len(*children); i++ {
				if child := (*children)[i]; child != nil {
					// If we enter this code path on sCU bailout, where we copy
					// oldVNode._children to newVNode._children, we need to update the old
					// children's _parent pointer to point to the newVNode (parentVNode
					// here).
					child.setParent(parentVNode)
					oldDom = insert(child, oldDom, parentDom, shouldPlace)
				}
			}
		}

		return oldDom
	} else if !sameNode(parentVNode.dom(), oldDom.n) {
		if shouldPlace {
			if oldDom.n != nil && js.Truthy(parentVNode.typeOf()) && !js.Truthy(js.Get(oldDom.n, "parentNode")) {
				oldDom = domValue{n: getDomSibling(parentVNode)}
			}
			if parentDom == nil {
				panic(js.ReadError(nil, "insertBefore"))
			}
			parentDom.InsertBefore(parentVNode.dom(), oldDom.n)
		}
		oldDom = parentVNode.domValueOf()
	}

	for {
		// oldDom = oldDom && oldDom.nextSibling: null stays null and undefined stays undefined
		if oldDom.n != nil {
			oldDom = domValue{n: getNode(oldDom.n, "nextSibling")}
		}
		if oldDom.n == nil || !js.Loose(js.Get(oldDom.n, "nodeType"), 8) {
			break
		}
	}

	return oldDom
}

// ToChildArray is toChildArray(children): the children flattened into an array, without null, undefined and
// booleans.
func ToChildArray(children any) []any {
	out := []any{}
	toChildArray(children, &out)
	return out
}

func toChildArray(children any, out *[]any) {
	if jsvalue.IsNullish(children) || js.TypeOf(children) == "boolean" {
	} else if jsvalue.IsArray(children) {
		for _, child := range jsvalue.Items(children) {
			toChildArray(child, out)
		}
	} else {
		*out = append(*out, children)
	}
}

// findMatchingIndex finds the old child that matches childVNode (same key and type), looking first at
// skewedIndex and then outwards from it; -1 when there is none.
func findMatchingIndex(childVNode *VNode, oldChildren []*VNode, skewedIndex, remainingOldChildren int) int {
	key := childVNode.key()
	typ := childVNode.typeOf()
	var oldVNode *VNode
	inRange := skewedIndex >= 0 && skewedIndex < len(oldChildren)
	if inRange {
		oldVNode = oldChildren[skewedIndex]
	}
	matched := oldVNode != nil && oldVNode.flags()&MATCHED == 0

	// We only need to perform a search if there are more children
	// (remainingOldChildren) to search. However, if the oldVNode we just looked
	// at skewedIndex was not already used in this diff, then there must be at
	// least 1 other (so greater than 1) remainingOldChildren to attempt to match
	// against. So the following condition checks that ensuring
	// remainingOldChildren > 1 if the oldVNode is not already used/matched. Else
	// if the oldVNode was null or matched, then there could needs to be at least
	// 1 (aka `remainingOldChildren > 0`) children to find and compare against.
	//
	// If there is an unkeyed functional VNode, that isn't a built-in like our Fragment,
	// we should not search as we risk re-using state of an unrelated VNode. (reverted for now)
	threshold := 0
	if matched {
		threshold = 1
	}
	shouldSearch := remainingOldChildren > threshold

	if (inRange && oldVNode == nil && jsvalue.IsNullish(key)) ||
		(matched && js.Loose(key, oldVNode.key()) && js.Loose(typ, oldVNode.typeOf())) {
		return skewedIndex
	} else if shouldSearch {
		x := skewedIndex - 1
		y := skewedIndex + 1
		for x >= 0 || y < len(oldChildren) {
			var childIndex int
			if x >= 0 {
				childIndex = x
				x--
			} else {
				childIndex = y
				y++
			}
			if childIndex >= len(oldChildren) {
				continue // oldChildren[childIndex] is undefined
			}
			oldVNode = oldChildren[childIndex]
			if oldVNode != nil && oldVNode.flags()&MATCHED == 0 && js.Loose(key, oldVNode.key()) && js.Loose(typ, oldVNode.typeOf()) {
				return childIndex
			}
		}
	}

	return -1
}
