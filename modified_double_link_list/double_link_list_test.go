package modified_double_link_list

import (
	"math/rand"
	"testing"
	"time"
)

func TestStartNodeDoubleLinkList(t *testing.T) {
	dll := NewDoubleLinkList()

	insertedNode := dll.Add("Janko", time.Now())

	if dll.start != insertedNode {
		t.Errorf("this is not same starting node as we expect")
	}
}

func TestRefreshNodeDoubleLinkList(t *testing.T) {
	dll := NewDoubleLinkList()

	nodes := []string{"janko", "is", "the", "best", "developer", "on", "the", "world"}
	var randomNode *Node

	randomIndex := rand.Intn(len(nodes))
	for index, value := range nodes {
		currentNode := dll.Add(value, time.Now())

		if index == randomIndex {
			randomNode = currentNode
		}
	}

	dll.Regenerate(randomNode, time.Now())

	if dll.start != randomNode {
		t.Errorf("this is not same starting node as we expect")
	}

	dll.AllNodes()
}

func TestNumberOfNodesDoubleLinkList(t *testing.T) {
	dll := NewDoubleLinkList()

	for _, value := range []string{"janko", "is", "the", "best", "developer", "on", "the", "world"} {
		_ = dll.Add(value, time.Now())
	}

	dll.AllNodes()
}

func TestDeleteNodeDoubleLinkList(t *testing.T) {
	dll := NewDoubleLinkList()

	nodes := []string{"janko", "is", "the", "best", "developer", "on", "the", "world"}
	var randomNode *Node

	randomIndex := rand.Intn(len(nodes))
	for index, value := range nodes {
		currentNode := dll.Add(value, time.Now())

		if index == randomIndex {
			randomNode = currentNode
		}
	}

	_ = dll.Delete(randomNode)

	dll.AllNodes()
}
