package quadtree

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
	/*
		fmt.Println("-------------")
		fmt.Println(len(contentHolder), len(contentHolder[0]))
		fmt.Println(q.height, q.width)
		fmt.Println()
	*/
	getFromNode(topLeftX, topLeftY, q.root.topLeftNode, contentHolder)
	getFromNode(topLeftX, topLeftY, q.root.bottomLeftNode, contentHolder)
	getFromNode(topLeftX, topLeftY, q.root.topRightNode, contentHolder)
	getFromNode(topLeftX, topLeftY, q.root.bottomRightNode, contentHolder)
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

	// Fill visible portion of node
	for y := startY; y < endY; y++ {
		for x := startX; x < endX; x++ {
			contentHolder[y+relativeTopY][x+relativeTopX] = node.content
		}
	}
}

// func (q Quadtree) GetContent(topLeftX, topLeftY int, contentHolder [][]int) {
// 	if q.root != nil {
// 		for i := 0; i < len(contentHolder); i++ {
// 			for j := 0; j < len(contentHolder[i]); j++ {
// 				contentHolder[i][j] = -1
// 			}
// 		}
// 	}
// 	/*
// 		fmt.Println("-------------")
// 		fmt.Println(len(contentHolder), len(contentHolder[0]))
// 		fmt.Println(q.height, q.width)
// 		fmt.Println()
// 	*/
// 	Get(topLeftX, topLeftY, q.root, contentHolder)
// }

// func Get(topLeftX, topLeftY int, root *node, contentHolder [][]int) {
// 	// Use stack to track nodes to process
// 	type stackEntry struct {
// 		node         *node
// 		relativeTopX int
// 		relativeTopY int
// 	}

// 	stack := []stackEntry{{
// 		node:         root,
// 		relativeTopX: root.topLeftX - topLeftX,
// 		relativeTopY: root.topLeftY - topLeftY,
// 	}}

// 	for len(stack) > 0 {
// 		// Pop last node
// 		current := stack[len(stack)-1]
// 		stack = stack[:len(stack)-1]

// 		node := current.node
// 		relativeTopX := current.relativeTopX
// 		relativeTopY := current.relativeTopY

// 		// Skip if out of bounds
// 		if relativeTopX >= len(contentHolder[0]) ||
// 			relativeTopY >= len(contentHolder) ||
// 			relativeTopX+node.width <= 0 ||
// 			relativeTopY+node.height <= 0 {
// 			continue
// 		}

// 		if node.isLeaf {
// 			// Calculate visible portion
// 			startX := max(0, -relativeTopX)
// 			startY := max(0, -relativeTopY)
// 			endX := min(node.width, len(contentHolder[0])-relativeTopX)
// 			endY := min(node.height, len(contentHolder)-relativeTopY)

// 			// Fill visible portion
// 			for y := startY; y < endY; y++ {
// 				for x := startX; x < endX; x++ {
// 					contentHolder[y+relativeTopY][x+relativeTopX] = node.content
// 				}
// 			}
// 			continue
// 		}

// 		// Push children to stack in reverse order (to maintain original processing order)
// 		if node.bottomRightNode != nil {
// 			stack = append(stack, stackEntry{node.bottomRightNode,
// 				node.bottomRightNode.topLeftX - topLeftX,
// 				node.bottomRightNode.topLeftY - topLeftY})
// 		}
// 		if node.bottomLeftNode != nil {
// 			stack = append(stack, stackEntry{node.bottomLeftNode,
// 				node.bottomLeftNode.topLeftX - topLeftX,
// 				node.bottomLeftNode.topLeftY - topLeftY})
// 		}
// 		if node.topRightNode != nil {
// 			stack = append(stack, stackEntry{node.topRightNode,
// 				node.topRightNode.topLeftX - topLeftX,
// 				node.topRightNode.topLeftY - topLeftY})
// 		}
// 		if node.topLeftNode != nil {
// 			stack = append(stack, stackEntry{node.topLeftNode,
// 				node.topLeftNode.topLeftX - topLeftX,
// 				node.topLeftNode.topLeftY - topLeftY})
// 		}
// 	}
// }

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
