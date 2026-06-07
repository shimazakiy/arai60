package main

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
type ListNode struct {
	Val  int
	Next *ListNode
}

func detectcycle(head *listnode) *listnode {
	slow := head
	fast := head
	// サイクルがあるかを判定
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next

		if slow == fast {
			break
		}
	}

	// サイクルがない場合
	if fast == nil || fast.Next == nil {
		return nil
	}

	slow = head

	// サイクルある前提でindex確認
	for fast != slow {
		slow = slow.Next
		fast = fast.Next
	}
	return slow
}
