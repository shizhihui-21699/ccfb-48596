package advisor

import "aquarium-advisor/internal/catalog"

// WaterPairConflictForTest 把内部水质两两冲突判定暴露给外部测试包。
func WaterPairConflictForTest(a, b catalog.Species) (string, string) {
	return waterPairConflict(a, b)
}
