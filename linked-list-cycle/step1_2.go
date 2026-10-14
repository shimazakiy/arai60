package linkedlistcycle

/**
* Definition for singly-linked list.
  type ListNode struct {
*     Val int
*     Next *ListNode
* }
*/

func hasCycleWithMap(head *ListNode) bool {
	visited := make(map[*ListNode]struct{})
	for node := head; node != nil; node = node.Next {
		if _, ok := visited[node]; ok {
			return true
		}
		visited[node] = struct{}{}
	}
	return false
}
