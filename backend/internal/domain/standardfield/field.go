package standardfield

type Field struct {
	Key         string `json:"key"`
	DisplayName string `json:"display_name"`
	DataType    string `json:"data_type"`
	Required    bool   `json:"required"`
	Builtin     bool   `json:"builtin"`
	System      bool   `json:"system"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

func Builtins() []Field {
	return []Field{
		{Key: "namespace", DisplayName: "Namespace", DataType: "string", Required: true, Builtin: true, System: true, Description: "AlertFlow 接入空间标识，由系统上下文注入", SortOrder: 1},
		{Key: "provider", DisplayName: "来源平台", DataType: "string", Required: true, Builtin: true, System: true, Description: "稳定的接入来源，例如 nightingale / alertmanager", SortOrder: 5},
		{Key: "alert_name", DisplayName: "名称", DataType: "string", Required: true, Builtin: true, Description: "统一告警名称", SortOrder: 10},
		{Key: "status", DisplayName: "状态", DataType: "enum", Required: true, Builtin: true, Description: "firing / resolved / unknown", SortOrder: 20},
		{Key: "severity", DisplayName: "等级", DataType: "enum", Required: true, Builtin: true, Description: "critical / warning / info", SortOrder: 30},
		{Key: "source", DisplayName: "告警源", DataType: "string", Required: false, Builtin: true, Description: "来源系统或采集器", SortOrder: 40},
		{Key: "event_kind", DisplayName: "事件类型", DataType: "string", Required: false, Builtin: true, Description: "平台侧事件类型", SortOrder: 50},
		{Key: "summary", DisplayName: "摘要", DataType: "string", Required: false, Builtin: true, Description: "短描述", SortOrder: 60},
		{Key: "description", DisplayName: "详情", DataType: "string", Required: false, Builtin: true, Description: "长描述", SortOrder: 70},
		{Key: "starts_at", DisplayName: "开始时间", DataType: "datetime", Required: false, Builtin: true, Description: "告警开始时间", SortOrder: 80},
		{Key: "ends_at", DisplayName: "结束时间", DataType: "datetime", Required: false, Builtin: true, Description: "告警结束时间", SortOrder: 90},
		{Key: "fingerprint", DisplayName: "告警指纹", DataType: "string", Required: false, Builtin: true, Description: "Alertmanager 单条告警指纹", SortOrder: 100},
		{Key: "generator_url", DisplayName: "详情链接", DataType: "url", Required: false, Builtin: true, Description: "图表、日志或规则链接", SortOrder: 110},
		{Key: "labels.instance", DisplayName: "实例", DataType: "string", Required: false, Builtin: true, Description: "实例、主机或 Pod", SortOrder: 120},
		{Key: "labels.job", DisplayName: "任务", DataType: "string", Required: false, Builtin: true, Description: "Prometheus job 或等价字段", SortOrder: 130},
		{Key: "labels.service", DisplayName: "服务", DataType: "string", Required: false, Builtin: true, Description: "业务服务名", SortOrder: 140},
		{Key: "labels.service_name", DisplayName: "服务名", DataType: "string", Required: false, Builtin: true, Description: "Alertmanager service_name 或等价业务服务名", SortOrder: 150},
		{Key: "labels.env", DisplayName: "环境", DataType: "string", Required: false, Builtin: true, Description: "prod / staging / test 等环境标签", SortOrder: 160},
		{Key: "labels.idc", DisplayName: "机房", DataType: "string", Required: false, Builtin: true, Description: "IDC、地域或可用区标签", SortOrder: 170},
		{Key: "labels.alertgroup", DisplayName: "告警组", DataType: "string", Required: false, Builtin: true, Description: "Alertmanager 告警分组标签", SortOrder: 180},
		{Key: "annotations.runbook_url", DisplayName: "Runbook", DataType: "url", Required: false, Builtin: true, Description: "处置文档链接", SortOrder: 190},
		{Key: "annotations.generator_url", DisplayName: "详情链接", DataType: "url", Required: false, Builtin: true, Description: "兼容旧映射的详情链接字段", SortOrder: 200},
		{Key: "source.receiver", DisplayName: "接收器", DataType: "string", Required: false, Builtin: true, Description: "Alertmanager receiver", SortOrder: 210},
		{Key: "source.external_url", DisplayName: "外部地址", DataType: "url", Required: false, Builtin: true, Description: "Alertmanager externalURL", SortOrder: 220},
		{Key: "source.group_key", DisplayName: "分组 Key", DataType: "string", Required: false, Builtin: true, Description: "Alertmanager groupKey", SortOrder: 230},
		{Key: "source.truncated_alerts", DisplayName: "截断数量", DataType: "number", Required: false, Builtin: true, Description: "Alertmanager truncatedAlerts", SortOrder: 240},
	}
}
