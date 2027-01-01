package core

// GetCheckResult 执行完整网络诊断并返回结构化结果。
// 具体检测项见 diag.go（基础链路 / 域名解析 / 外网连通 / 应用层 / 代理与安全）。
func GetCheckResult() Diagnosis {
	return RunDiagnosis()
}
