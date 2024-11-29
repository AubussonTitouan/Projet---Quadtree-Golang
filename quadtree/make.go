package quadtree

import (
	"fmt"
)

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
	//q.root.isHomogeneous()
	fmt.Println(q.GetAsText("quadtree"))

	return q
}

// isHomogeneous vérifie si le contenu d'un noeud est homogène.
// Si ce n'est pas une feuille mais qu'il est homogène, on l'agrandit et le transforme en feuille.
// Ainsi un appel sur la route principale permet d'optimiser le quadtree. (Fonction récursive)
func (n *node) isHomogeneous() (homogenous bool) {
	if n.isLeaf {
		return true
	}
	if n.bottomLeftNode.isHomogeneous() && n.bottomRightNode.isHomogeneous() && n.topLeftNode.isHomogeneous() && n.topRightNode.isHomogeneous() {
		content := n.topLeftNode.content

		if n.topRightNode.content == content || n.bottomLeftNode.content == content || n.bottomRightNode.content == content {
			n.content = content
			n.isLeaf = true
			n.width = n.topLeftNode.width + n.topRightNode.width
			n.height = n.topLeftNode.height + n.bottomLeftNode.height
			n.topLeftNode, n.topRightNode, n.bottomLeftNode, n.bottomRightNode = nil, nil, nil, nil // Let the Garbage Collector do its job
			return true
		}
		return false
	}
	return false
}

/*
 * appendChildren permet de créer les enfants d'un noeud et de leur attribuer leur contenu.
 */
func (n *node) appendChildren(content [][]int) {
	w, h := n.width, n.height

	// Base case - don't split if too small
	if w <= 1 || h <= 1 {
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
}
