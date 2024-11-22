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
		},
	}

	q.root.appendChildren(floorContent)
	q.root.isHomogeneous()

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

func (n *node) getContentSlice(content [][]int) (slice [][]int) {
	return content[n.topLeftY : n.topLeftY+n.height][n.topLeftX : n.topLeftX+n.width]
}

/*
 * appendChildren permet de créer les enfants d'un noeud et de leur attribuer leur contenu.
 */
func (n *node) appendChildren(content [][]int) {

	h := len(content)
	w := len(content[0])

	if h == 1 && w == 1 {
		n.content = content[0][0]
		n.isLeaf = true
		return
	}

	childTopLeft := &node{
		width:    w / 2,
		height:   h / 2,
		topLeftX: n.topLeftX,
		topLeftY: n.topLeftY,
	}
	childTopRight := &node{
		width:    w - w/2,
		height:   h / 2,
		topLeftX: n.topLeftX + w/2,
		topLeftY: n.topLeftY,
	}
	childBottomLeft := &node{
		width:    w / 2,
		height:   h - h/2,
		topLeftX: n.topLeftX,
		topLeftY: n.topLeftY + h/2,
	}
	childBottomRight := &node{
		width:    w - w/2,
		height:   h - h/2,
		topLeftX: n.topLeftX + w/2,
		topLeftY: n.topLeftY + h/2,
	}

	if h > 1 && w > 1 {
		childTopLeft.appendChildren(childTopLeft.getContentSlice(content))         // TopLeft
		childTopRight.appendChildren(childTopRight.getContentSlice(content))       // TopRight
		childBottomLeft.appendChildren(childBottomLeft.getContentSlice(content))   // BotomLeft
		childBottomRight.appendChildren(childBottomRight.getContentSlice(content)) // BotomRight
	} else {
		if h == 1 { // Case where h = 1 and w = 1 is already handled, so we can assume that w = 2
			childTopLeft.content = content[0][0]
			childTopLeft.height = 1 // We need to set the height to 1 because 1/2 = 0 (in the definition of children)
			childTopLeft.isLeaf = true

			childTopRight.content = content[0][1]
			childTopRight.height = 1
			childTopRight.isLeaf = true
		} else { // We can assume that h = 2 and w = 1
			childTopLeft.content = content[0][0]
			childTopLeft.width = 1
			childTopLeft.isLeaf = true

			childBottomLeft.content = content[1][0]
			childBottomLeft.width = 1
			childBottomLeft.isLeaf = true
		}
	}
}
