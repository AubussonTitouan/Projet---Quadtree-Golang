/*


░░░░░░░░░░░░▄▄░░░░░░░░░░░░░░░░░░░░░░
░░░░░░░░░░▄▄█▀▀▀███▀▀▀▄▄▄░░░░░░░░░░░
░░░░░░▄▄▀▀▄▄▄▄▄▄▄▄▄██▄▄░░████▀▀░░░░░
░░░░▄▀░░░░▀█▄░░░░▀██▀░░░▀██▄▄▀▄▄░░░░
░░▄▀░░░░░░░░░▀▀▀▀▀▀░░░░░░▀▄░▀████░░░
░▄▀░░░░░░▄█░▄▄▄▄▀▀▀▀▀▀▀▄▄▄░▀▀▀▀▀░█▄░
▄▀░░░░░░░░█▄░░░░░░░▀▀▀▀▄▄▄▀█▄░░░░░█░
█░░░░░░░░░░░░░░░░░░░░░░░░░▀░▀█░░░░░█
█░░░░░░░░░░░░░░░░░░░░░░░░░░░░▀█░░░░█
▀▄░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░▄█
░█▄░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░█░
░░▀▄░░░░░░░░░░░░░░░░░░░░░░░░░░░░░█░░
░░░▀█▄░░░░░░░░░░░░░░░░░░░░░░░░░▄▀░░░
░░░░░░▀▄▄░░░░░░░░░░░░░░░░░░░▄▄▀░░░░░
░░░░░░░░░▀▀▄▄▄░░░░░░░░░▄▄▄▀▀░░░░░░░░
░░░░░░░░░░░░░░▀▀▀▀▀█▀▀▀░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░░█████░░░░░░░░░░░░░
░░░░░░░░░░░░░░░░░█░█░░░██░░░░░░░░░░░
░░░░░░░░░░░░░░░░█░░██░░░░█░░░░░░░░░░
░░░░░░░░░░░░░░░█░░░░██░░░░█░░░░░░░░░
░░░░░░░░░░░░░░█░░░░░░██░░░░██░░░░░░░
░░░░░░░░░░░▄██░░░░░░░░██░░░░█▄░░░░░░
░░░░░░░░░░░▄█░░░░░░░░░░██░░░░█▄░░░░░
░░░░░░░░░░░░░░░░░░░░░░░██░░░░░░░░░░░


*/

package quadtree

// MakeFromArray construit un quadtree représentant un terrain
// étant donné un tableau représentant ce terrain.
func MakeFromArray(floorContent [][]int) (q Quadtree) {
	q = Quadtree{
		width:  len(floorContent[0]),
		height: len(floorContent),
		root: &node{
			width:    len(floorContent[0]),
			height:   len(floorContent),
			topLeftX: 0,
			topLeftY: 0,
			isLeaf:   false,
		},
	}

	q.root.appendChildren(floorContent)

	return q
}

/*
 * appendChildren permet de créer les enfants d'un noeud et de leur attribuer leur contenu.
 */
func (n *node) appendChildren(content [][]int) {
	w, h := n.width, n.height

	if w == 0 || h == 0 {
		n.isLeaf = true
		n.content = 0
		return
	}

	// Base case - don't split if too small
	if w == 1 && h == 1 {
		n.isLeaf = true
		n.content = content[n.topLeftY][n.topLeftX]
		return
	}

	// Calculate child dimensions
	childWidth := w / 2
	childHeight := h / 2

	// Create child nodes with correct coordinates
	n.topLeftNode = &node{
		width:    childWidth,
		height:   childHeight,
		topLeftX: n.topLeftX,
		topLeftY: n.topLeftY,
		isLeaf:   false,
	}

	n.topRightNode = &node{
		width:    w - childWidth,
		height:   childHeight,
		topLeftX: n.topLeftX + childWidth,
		topLeftY: n.topLeftY,
		isLeaf:   false,
	}

	n.bottomLeftNode = &node{
		width:    childWidth,
		height:   h - childHeight,
		topLeftX: n.topLeftX,
		topLeftY: n.topLeftY + childHeight,
		isLeaf:   false,
	}

	n.bottomRightNode = &node{
		width:    w - childWidth,
		height:   h - childHeight,
		topLeftX: n.topLeftX + childWidth,
		topLeftY: n.topLeftY + childHeight,
		isLeaf:   false,
	}

	// Recursive calls only if dimensions allow
	for _, child := range []*node{n.topLeftNode, n.topRightNode, n.bottomLeftNode, n.bottomRightNode} {
		child.appendChildren(content)
	}

	isHomogeneous := true
	childContent := -1

	for _, child := range []*node{n.topLeftNode, n.topRightNode, n.bottomLeftNode, n.bottomRightNode} {
		if child.width == 0 || child.height == 0 {
			continue
		}

		if child.isLeaf {
			if childContent == -1 {
				childContent = child.content
			} else if child.content != childContent {
				isHomogeneous = false
				break
			}
		} else {
			isHomogeneous = false
			break
		}

	}

	if isHomogeneous {
		n.isLeaf = true
		n.content = childContent

		// Set all children nodes to nil to make GC make its job
		n.topLeftNode = nil
		n.topRightNode = nil
		n.bottomLeftNode = nil
		n.bottomRightNode = nil

	}

}
