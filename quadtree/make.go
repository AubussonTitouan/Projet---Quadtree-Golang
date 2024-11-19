package quadtree

// MakeFromArray construit un quadtree représentant un terrain
// étant donné un tableau représentant ce terrain.
func MakeFromArray(floorContent [][]int) (q Quadtree) {

	return q
}

// isHomogeneous vérifie si le contenu d'un noeud est homogène.
// Si ce n'est pas une feuille mais qu'il est homogène, on l'agrandit et le transforme en feuille.a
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

	childTopLeft := node{
		width:    w / 2,
		height:   h / 2,
		topLeftX: n.topLeftX,
		topLeftY: n.topLeftY,
	}
	childTopRight := node{
		width:    w - w/2,
		height:   h / 2,
		topLeftX: n.topLeftX + w/2,
		topLeftY: n.topLeftY,
	}
	childBottomLeft := node{
		width:    w / 2,
		height:   h - h/2,
		topLeftX: n.topLeftX,
		topLeftY: n.topLeftY + h/2,
	}
	childBottomRight := node{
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
		if h == 1 && w > 1 {

		}
	}
}
