package admin

import pb "proto/platform/go"

// GetSortItems 根據items的排列順序重新組出正確的items
func GetSortItems(items []*pb.SortReq_Sort) []*pb.SortReq_Sort {
	if len(items) == 0 {
		return items
	}

	minSort := items[0].Sort
	for i := range items {
		if items[i].Sort < minSort {
			minSort = items[i].Sort
		}
	}

	for i := range items {
		items[i].Sort = minSort + int32(i)
	}

	return items
}
