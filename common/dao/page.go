package dao

// PageResult 通用分页返回结构体
type PageResult struct {
	List      interface{} `json:"list"`      // 分页数据列表
	Total     int64       `json:"total"`     // 总数据条数
	Page      int         `json:"page"`      // 当前页码（从1开始）
	PageSize  int         `json:"pageSize"`  // 每页条数
	TotalPage int64       `json:"totalPage"` // 总页数
}

// calcTotalPage 计算总页数
func calcTotalPage(total int64, pageSize int) int64 {
	if pageSize <= 0 {
		return 0
	}
	if total%int64(pageSize) == 0 {
		return total / int64(pageSize)
	}
	return total/int64(pageSize) + 1
}
