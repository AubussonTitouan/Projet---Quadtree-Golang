package quadtree

import "gitlab.univ-nantes.fr/jezequel-l/quadtree/configuration"

// GetContent remplit le tableau contentHolder (qui représente
// un terrain dont la case le plus en haut à gauche a pour coordonnées
// (topLeftX, topLeftY)) à partir du qadtree q.
func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {
	if q.root != nil {
		for i := 0; i < len(contentHolder); i++ {
			for j := 0; j < len(contentHolder[i]); j++ {
				contentHolder[i][j] = -1
			}
		}
	}

	getFromNode(topLeftX, topLeftY, q.root.topLeftNode, contentHolder)
	getFromNode(topLeftX, topLeftY, q.root.bottomLeftNode, contentHolder)
	getFromNode(topLeftX, topLeftY, q.root.topRightNode, contentHolder)
	getFromNode(topLeftX, topLeftY, q.root.bottomRightNode, contentHolder)

	//getContentIteratif(q.root, topLeftX, topLeftY, q.width, q.height, contentHolder)

}

func getFromNode(topLeftX, topLeftY int, node *node, contentHolder [][]int) {
	relativeTopX, relativeTopY := node.topLeftX-topLeftX, node.topLeftY-topLeftY

	// Skip if the node is entierely out of bounds
	if relativeTopX >= len(contentHolder[0]) || relativeTopY >= len(contentHolder) || relativeTopX+node.width <= 0 || relativeTopY+node.height <= 0 {
		return
	}

	if !node.isLeaf {
		getFromNode(topLeftX, topLeftY, node.topLeftNode, contentHolder)
		getFromNode(topLeftX, topLeftY, node.bottomLeftNode, contentHolder)
		getFromNode(topLeftX, topLeftY, node.topRightNode, contentHolder)
		getFromNode(topLeftX, topLeftY, node.bottomRightNode, contentHolder)
		return
	}

	// Only get the visible offset
	startX := max(0, -relativeTopX)
	startY := max(0, -relativeTopY)
	endX := min(node.width, len(contentHolder[0])-relativeTopX)
	endY := min(node.height, len(contentHolder)-relativeTopY)

	debugColor := (node.topLeftX*7 + node.topLeftY*13) % 4

	// Fill visible portion of node
	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {
			if configuration.Global.DebugMode {
				contentHolder[y+relativeTopY][x+relativeTopX] = debugColor
				continue
			}
			contentHolder[y+relativeTopY][x+relativeTopX] = node.content

		}
	}
}

/*
func getFromNode(topLeftX, topLeftY int, root *node, contentHolder [][]int) {
	type stackEntry struct {
		node         *node
		relativeTopX int
		relativeTopY int
	}

	stack := []stackEntry{{
		node:         root,
		relativeTopX: root.topLeftX - topLeftX,
		relativeTopY: root.topLeftY - topLeftY,
	}}

	for len(stack) > 0 {
		// Pop the last node from the stack
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		node := current.node
		relativeTopX := current.relativeTopX
		relativeTopY := current.relativeTopY

		// Skip if the node is entirely out of bounds
		if relativeTopX >= len(contentHolder[0]) || relativeTopY >= len(contentHolder) ||
			relativeTopX+node.width <= 0 || relativeTopY+node.height <= 0 {
			continue
		}

		if !node.isLeaf {
			// Push children to stack
			if node.topLeftNode != nil {
				stack = append(stack, stackEntry{node.topLeftNode, node.topLeftNode.topLeftX - topLeftX, node.topLeftNode.topLeftY - topLeftY})
			}
			if node.topRightNode != nil {
				stack = append(stack, stackEntry{node.topRightNode, node.topRightNode.topLeftX - topLeftX, node.topRightNode.topLeftY - topLeftY})
			}
			if node.bottomLeftNode != nil {
				stack = append(stack, stackEntry{node.bottomLeftNode, node.bottomLeftNode.topLeftX - topLeftX, node.bottomLeftNode.topLeftY - topLeftY})
			}
			if node.bottomRightNode != nil {
				stack = append(stack, stackEntry{node.bottomRightNode, node.bottomRightNode.topLeftX - topLeftX, node.bottomRightNode.topLeftY - topLeftY})
			}
			continue
		}

		// Only get the visible offset
		startX := max(0, -relativeTopX)
		startY := max(0, -relativeTopY)
		endX := min(node.width, len(contentHolder[0])-relativeTopX)
		endY := min(node.height, len(contentHolder)-relativeTopY)

		debugColor := (node.topLeftX*7 + node.topLeftY*13) % 9

		// Fill visible portion of node
		for y := startY; y < endY; y++ {
			for x := startX; x < endX; x++ {
				if configuration.Global.DebugMode {
					contentHolder[y+relativeTopY][x+relativeTopX] = debugColor
				} else {
					contentHolder[y+relativeTopY][x+relativeTopX] = node.content
				}
			}
		}
	}
}
*/

func getContentIteratif(root *node, topLeftX int, topLeftY int, width int, height int, contentHolder [][]int) {
	stack := []*node{root}

	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if n.topLeftX+n.width-1 < topLeftX || n.topLeftX > topLeftX+len(contentHolder[0])-1 || n.topLeftY+n.height-1 < topLeftY || n.topLeftY > topLeftY+len(contentHolder)-1 {
			continue
		}

		if n.isLeaf {
			for x := max(n.topLeftX, topLeftX); x < min(n.topLeftX+n.width, topLeftX+len(contentHolder[0])); x++ {
				for y := max(n.topLeftY, topLeftY); y < min(n.topLeftY+n.height, topLeftY+len(contentHolder)); y++ {
					contentHolder[y-topLeftY][x-topLeftX] = n.content
				}
			}
		} else {
			if n.topLeftNode != nil {
				stack = append(stack, n.topLeftNode)
			}
			if n.topRightNode != nil {
				stack = append(stack, n.topRightNode)
			}
			if n.bottomLeftNode != nil {
				stack = append(stack, n.bottomLeftNode)
			}
			if n.bottomRightNode != nil {
				stack = append(stack, n.bottomRightNode)
			}
		}
	}
}

/*
_/﹋\_
(҂`_´)
<,︻╦╤─ ҉ - -
_/﹋\_

Helper functions
*/
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
