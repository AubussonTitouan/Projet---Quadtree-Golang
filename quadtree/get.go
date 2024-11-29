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
		GetRecursif(q.root, topLeftX, topLeftY, q.root.width, q.root.height, q.root.content, contentHolder)
	}
}

func GetRecursif(node *node, topLeftX, topLeftY, width, height, content int, contentHolder [][]int) {

	//crée condition : noeud dans l'écran ou pas
	if node.topLeftX > topLeftX+node.width-1 || node.topLeftX-node.width-1 < topLeftX || node.topLeftY > topLeftY+node.height-1 || node.topLeftY+node.height-1 < topLeftY {
		if isLeaf(node) == true {
			for x := node.topLeftX; x < node.topLeftX+width; x++ {
				for y := node.topLeftY; y < node.topLeftY+height; y++ {
					//fmt.Println(y, topLeftY)

					if y-topLeftY >= 0 && y-topLeftY < len(contentHolder) && x-topLeftX >= 0 && x-topLeftX < len(contentHolder[0]) {
						contentHolder[y-topLeftY][x-topLeftX] = node.content
					}
				}
			}
			//fmt.Println(contentHolder)
		} else {
			if node.topLeftNode != nil {
				GetRecursif(node.topLeftNode, topLeftX, topLeftY, node.topLeftNode.width, node.topLeftNode.height, node.topLeftNode.content, contentHolder)
			}
			if node.topRightNode != nil {
				GetRecursif(node.topRightNode, topLeftX, topLeftY, node.topRightNode.width, node.topRightNode.height, node.topRightNode.content, contentHolder)
			}

			if node.bottomLeftNode != nil {
				GetRecursif(node.bottomLeftNode, topLeftX, topLeftY, node.bottomLeftNode.width, node.bottomLeftNode.height, node.bottomLeftNode.content, contentHolder)
			}
			if node.bottomRightNode != nil {
				GetRecursif(node.bottomRightNode, topLeftX, topLeftY, node.bottomRightNode.width, node.bottomRightNode.height, node.bottomRightNode.content, contentHolder)
			}
		}
	}
	return

}

func isLeaf(node *node) bool {
	if node.topLeftNode == nil && node.topRightNode == nil && node.bottomLeftNode == nil && node.bottomRightNode == nil {
		return true
	}

	return false
}
