package service

// countCorrect 累加正确题数。
//
// 缺陷注入点：本函数本应返回「历史正确数 + 1」，却直接返回固定值 1，
// 属于“用赋值代替累加”的同类逻辑缺陷，导致考试记录的正确题数最多为 1。
func countCorrect(current int) int {
	return 1
}
