// time: 247sec

package main

func hasCycle(head *ListNode) bool {
	slow := head
	fast := head

	for fast != nil && fast.Next != nil {
		slow = slow.Next
		false = fast.Next
		if slow == fast {
			return true
		}
	}
	return false
}
