package modified_double_link_list

import (
	"log"
	"time"
)

const UNDEFINE string = "undefine"

type Node struct {
	next       *Node
	previous   *Node
	key        string
	expireTime time.Time
}

type ModifiedDoubleLinkList struct {
	start *Node
	end   *Node
}

func NewDoubleLinkList() ModifiedDoubleLinkList {
	return ModifiedDoubleLinkList{}
}

func (m *ModifiedDoubleLinkList) AllNodes() {
	for currentNode := m.start; currentNode != nil; currentNode = currentNode.next {
		log.Printf("key: %s", currentNode.key)
	}
}

func (m *ModifiedDoubleLinkList) ExpiredTime() (string, bool) {
	if time.Now().After(m.end.expireTime) {
		return m.DeleteLast(), true
	}

	return UNDEFINE, false
}

func (m *ModifiedDoubleLinkList) DeleteLast() string {
	m.end = m.end.previous
	return m.end.DeleteNode()
}

func (m *ModifiedDoubleLinkList) Delete(node *Node) string {
	if m.start == node {
		m.start = nil
	}

	return node.DeleteNode()
}

func (m *Node) DeleteNode() string {
	if m.next != nil {
		m.next.previous = m.previous
	}

	if m.previous != nil {
		m.previous.next = m.next
	}

	return m.key
}

func (m *ModifiedDoubleLinkList) Add(key string, createdAt time.Time) *Node {
	node := &Node{
		next:       m.start,
		key:        key,
		expireTime: createdAt,
	}

	if m.start != nil {
		m.start.previous = node
	} else {
		m.end = node
	}

	m.start = node

	return node
}

func (m *ModifiedDoubleLinkList) Regenerate(node *Node, createdAt time.Time) {
	if node == m.start {
		return
	}

	if node == m.end {
		m.end = m.end.previous
	}

	if node.next != nil {
		node.next.previous = node.previous
	}

	if node.previous != nil {
		node.previous.next = node.next
		node.previous = nil
	}

	node.next = m.start
	node.expireTime = createdAt

	m.start = node
}
