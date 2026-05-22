package eventlog

import "time"

type Query struct {
	Query       string
	Namespace   string
	Status      string
	Severity    string
	ParseStatus string
	Start       time.Time
	End         time.Time
	Limit       int
}

type SuggestionQuery struct {
	Kind   string
	Label  string
	Prefix string
	Start  time.Time
	End    time.Time
	Limit  int
}

type Event struct {
	Timestamp            time.Time
	ID                   string
	ReceivedAt           string
	Namespace            string
	Provider             string
	ParseStatus          string
	ErrorMessage         string
	EventBuildRuleID     string
	EventBuildRuleName   string
	DedupKey             string
	GroupKey             string
	StormKey             string
	DedupStatus          string
	DuplicateCount       int
	AlertName            string
	Status               string
	Severity             string
	Instance             string
	Summary              string
	Fields               map[string]string
	RawStored            bool
	Raw                  map[string]any
	Labels               map[string]string
	Acknowledged         bool
	AcknowledgedByUserID int64
	AcknowledgedByName   string
	AcknowledgedAt       *time.Time
}

type QuerySyntaxError struct {
	Message string
}

func (e QuerySyntaxError) Error() string {
	if e.Message == "" {
		return "LokiSQL 语法错误"
	}
	return e.Message
}
